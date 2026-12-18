// Package terminal mirrors the active Termius session and forwards explicit input.
package terminal

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/Wang-Yu-Che/even-g2-go/g2"
	"github.com/Wang-Yu-Che/even-g2-go/protocol"
)

const PackageName = "com.wangyuche.evenapp.terminal"
const ContainerName = "terminal-live"

// ErrDisplayDeferred asks the mirror to retry its latest frame after BLE backpressure.
var ErrDisplayDeferred = errors.New("terminal display deferred")

// Frame carries visible terminal text and the unaccepted styled suffix.
type Frame struct {
	Text       string
	Suggestion string
}

type Hooks struct {
	Display func(context.Context, Frame, bool) error
	Exit    func() error
	Error   func(error)
	Stopped func()
}

type App struct {
	hooks     Hooks
	ctx       context.Context
	mu        sync.Mutex
	cancel    context.CancelFunc
	worker    *InputSession
	activeCtx context.Context
	runs      sync.WaitGroup
}

func New(hooks Hooks) *App                     { return &App{hooks: hooks} }
func (*App) ID() string                        { return "terminal" }
func (*App) MenuItem() g2.MenuItem             { return g2.MenuItem{PackageName: PackageName, Name: "Terminal"} }
func (a *App) Start(ctx context.Context) error { a.ctx = ctx; return nil }

func (a *App) HandleEvent(event protocol.EvenHubEvent) bool {
	if event.Kind == protocol.EvenHubEventMenu {
		a.Cancel()
		if event.PackageName != PackageName {
			return false
		}
		a.launch()
		return true
	}
	if event.Kind == protocol.EvenHubEventSystem {
		switch event.Type {
		case protocol.EvenHubEventForegroundExit, protocol.EvenHubEventSystemExit, protocol.EvenHubEventAbnormalExit:
			return a.Cancel()
		}
	}
	if event.Type == protocol.EvenHubEventDoubleClick && (event.Kind == protocol.EvenHubEventSystem || event.Name == ContainerName) && a.Cancel() {
		if err := a.hooks.Exit(); err != nil {
			a.hooks.Error(err)
		}
		return true
	}
	return false
}

type InputSession struct {
	ctx   context.Context
	stdin io.WriteCloser
	reply chan string
	mu    sync.Mutex
}

// Active reports whether the glasses have opened the terminal mirror.
func (a *App) Active() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cancel != nil
}

// InputSession returns the worker bound to the currently displayed terminal.
func (a *App) InputSession() *InputSession {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.worker
}

func (worker *InputSession) Active() bool { return worker != nil && worker.ctx.Err() == nil }

func (a *App) Input(op, value string) error {
	return a.InputSession().Input(op, value)
}

func (worker *InputSession) Input(op, value string) error {
	if worker == nil {
		return errors.New("请先在眼镜打开 Terminal，等待连接")
	}
	worker.mu.Lock()
	defer worker.mu.Unlock()
	if !worker.Active() {
		return errors.New("Terminal 已退出")
	}
	if err := json.NewEncoder(worker.stdin).Encode(map[string]string{"op": op, "value": value}); err != nil {
		return err
	}
	select {
	case reply := <-worker.reply:
		if reply != "" {
			return errors.New(reply)
		}
		return nil
	case <-worker.ctx.Done():
		return errors.New("Terminal 已退出")
	}
}

func (a *App) launch() {
	a.mu.Lock()
	if a.cancel != nil {
		a.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	a.activeCtx = ctx
	a.runs.Add(1)
	a.mu.Unlock()
	go func() {
		defer a.runs.Done()
		defer cancel()
		defer func() {
			a.mu.Lock()
			if a.activeCtx == ctx {
				a.cancel = nil
				a.worker = nil
				a.activeCtx = nil
				if a.hooks.Stopped != nil {
					a.hooks.Stopped()
				}
			}
			a.mu.Unlock()
		}()
		if err := a.run(ctx); err != nil && ctx.Err() == nil {
			a.hooks.Error(err)
		}
	}()
}

func (a *App) Cancel() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel == nil {
		return false
	}
	a.cancel()
	a.cancel = nil
	a.worker = nil
	a.activeCtx = nil
	if a.hooks.Stopped != nil {
		a.hooks.Stopped()
	}
	return true
}

func (a *App) Stop() error {
	a.Cancel()
	a.runs.Wait()
	return nil
}

// Use the same adapter as the installed Termius MCP server. Keeping
// one process alive preserves its CDP connection between samples.
const captureScript = `
import asyncio, hashlib, json, sys, time
import server
from server import (Page, _resolve, claim_terminal, release_terminal,
                    _tab_lock, _require_claim, _validate_text, KEYS)

# Extend only this process's versioned bridge. Other MCP clients keep their
# original bridge, including any active captures or transfers.
read_marker = "        before_cursor: curRow ? curRow.translateToString(false, 0, b.cursorX) : '',"
suggestion_field = """        suggestion: (() => {
          try {
          let suffix = '', colored = false;
          const start = b.baseY + b.cursorY;
          for (let row = start; row < afterLogicalLine(b, pr); row++) {
            const line = b.getLine(row);
            if (!line) break;
            for (let col = row === start ? b.cursorX : 0; col < line.length; col++) {
              const cell = line.getCell(col);
              if (!cell || cell.getWidth() === 0) continue;
              const chars = cell.getChars();
              if (!chars) { suffix += ' '; continue; }
              let dim = cell.isDim() || (cell.isFgPalette() && cell.getFgColor() === 8);
              if (!dim && cell.isFgRGB()) {
                const color = cell.getFgColor();
                const r = (color >> 16) & 255, g = (color >> 8) & 255, bl = color & 255;
                dim = Math.max(r, g, bl) < 170 && Math.max(r, g, bl) - Math.min(r, g, bl) < 16;
              }
              if (chars.trim() && !dim) return '';
              if (chars.trim() && dim) colored = true;
              suffix += chars;
            }
          }
          return colored ? suffix.trimEnd() : '';
          } catch (_) { return ''; }
        })(),"""
bridge = server.BRIDGE
read_start = bridge.find("    read(id, from) {")
if read_start >= 0 and read_marker in bridge[read_start:]:
    before, after = bridge[:read_start], bridge[read_start:]
    bridge = before + after.replace(read_marker, read_marker + "\n" + suggestion_field, 1)
    bridge_id = hashlib.sha1(bridge.encode()).hexdigest()[:12]
    server.KC = "window.__kcBridges[" + json.dumps(bridge_id) + "]"
    server.INSTALL = server._install_script(bridge_id, bridge)

async def read_frame():
    async with Page() as p:
        session = await _resolve(p, target)
        data = await p.call("read", session["id"])
        warning = server._window_warning(p)
    lines = server._clean(data["lines"])[-12:]
    body = server._render(lines, limit=12)
    suggestion = data.get("suggestion", "")
    prompt = server.ANSI.sub("", data["prompt_line"]).rstrip()
    # Only mark a suffix of the last visible logical line. In full-screen
    # programs, cursor movement or unrelated gray output must remain ordinary.
    if not lines or lines[-1] != prompt or not prompt.endswith(suggestion) or warning:
        suggestion = ""
    frame = f"[{session['name']}]\n" + body + (f"\n{warning}" if warning else "")
    return frame, suggestion

target = None
KEYS = {**KEYS, "ctrl-a": "\x01", "ctrl-b": "\x02", "ctrl-e": "\x05",
        "ctrl-f": "\x06", "ctrl-h": "\x08", "ctrl-k": "\x0b", "ctrl-n": "\x0e",
        "ctrl-p": "\x10", "ctrl-t": "\x14", "ctrl-w": "\x17",
        "delete": "\x1b[3~", "home": "\x1b[H", "end": "\x1b[F",
        "pageup": "\x1b[5~", "pagedown": "\x1b[6~"}

def emit(kind, value):
    print(json.dumps({kind: value}, ensure_ascii=False), flush=True)

async def input_loop():
    global target
    while True:
        line = await asyncio.to_thread(sys.stdin.readline)
        if not line:
            return
        try:
            req = json.loads(line)
            op, value = req["op"], req["value"]
            if op == "enable":
                if target is None:
                    async with Page() as p:
                        session = await _resolve(p, None)
                    await claim_terminal(session["id"])
                    target = session["id"]
            elif op == "disable":
                if target is not None:
                    old, target = target, None
                    await release_terminal(old)
            else:
                if target is None:
                    raise RuntimeError("请先开启终端输入")
                if op == "text":
                    _validate_text(value)
                elif op == "key":
                    value = KEYS[value]
                else:
                    raise ValueError("unknown terminal input")
                async with Page() as p:
                    session = await _resolve(p, target, strict=True)
                    if not session["connected"] and session["protocol"] != "local":
                        raise RuntimeError("Termius 会话已断开")
                    async with _tab_lock(session):
                        _require_claim(session)
                        await p.call("input", target, value)
            emit("reply", "")
        except Exception as e:
            emit("reply", str(e))

async def capture():
    previous = None
    while True:
        started = time.monotonic()
        try:
            frame, suggestion = await read_frame()
        except Exception:
            frame, suggestion = "请打开 Termius 终端会话", ""
        current = (frame, suggestion)
        if current != previous:
            print(json.dumps({"frame": frame, "suggestion": suggestion}, ensure_ascii=False), flush=True)
            previous = current
        await asyncio.sleep(max(0, 0.1 - (time.monotonic() - started)))

async def main():
    await asyncio.gather(input_loop(), capture())

asyncio.run(main())
`

func (a *App) run(ctx context.Context) error {
	if err := a.hooks.Display(ctx, Frame{Text: "正在连接 Termius…"}, true); err != nil {
		return err
	}
	dir := os.Getenv("EVEN_TERMIUS_MCP_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dir = filepath.Join(home, "Project", "wych", "termius-mcp")
	}
	cmd := exec.CommandContext(ctx, filepath.Join(dir, ".venv", "bin", "python"), "-u", "-c", captureScript)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TERMIUS_AUTO_WAKE=0")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stdin, err := cmd.StdinPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		return a.hooks.Display(ctx, Frame{Text: "Termius MCP 未找到\n请检查 EVEN_TERMIUS_MCP_DIR"}, false)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	workerCtx, stop := context.WithCancel(ctx)
	defer stop()
	worker := &InputSession{ctx: workerCtx, stdin: stdin, reply: make(chan string, 1)}
	a.mu.Lock()
	if ctx.Err() != nil {
		a.mu.Unlock()
		return ctx.Err()
	}
	a.worker = worker
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		if a.worker == worker {
			a.worker = nil
		}
		a.mu.Unlock()
	}()
	frames := make(chan Frame, 1)
	go func() {
		defer close(frames)
		defer stop()
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 4096), 128*1024)
		for scanner.Scan() {
			var message map[string]string
			if json.Unmarshal(scanner.Bytes(), &message) != nil {
				continue
			}
			if reply, ok := message["reply"]; ok {
				select {
				case worker.reply <- reply:
				case <-workerCtx.Done():
					return
				}
				continue
			}
			frame, ok := message["frame"]
			if !ok {
				continue
			}
			select {
			case <-frames:
			default:
			}
			select {
			case frames <- Frame{Text: frame, Suggestion: message["suggestion"]}:
			case <-ctx.Done():
				return
			}
		}
	}()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	var last, pending Frame
	var pendingValid bool
	var retryAt time.Time
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			select {
			case frame, ok := <-frames:
				if !ok {
					return errors.New("Termius 采集进程已退出")
				}
				// Keep only the latest frame, including during a retry.
				pending = frame
				pendingValid = pendingValid || frame != last
			default:
			}
			if !pendingValid || time.Now().Before(retryAt) {
				continue
			}
			if err := a.hooks.Display(ctx, pending, false); errors.Is(err, ErrDisplayDeferred) {
				retryAt = time.Now().Add(time.Second)
				continue
			} else if err != nil {
				return err
			}
			last = pending
			pendingValid = false
		}
	}
}
