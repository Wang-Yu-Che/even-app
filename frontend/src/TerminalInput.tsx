import { useEffect, useRef, useState } from "react";
import { Keyboard, CornerDownLeft, Delete } from "lucide-react";
import { EvenService } from "../bindings/even-glasses/internal/desktop";
import { TextArea } from "@radix-ui/themes";
import { Button, Toggle } from "./desktop-ui";

export function TerminalInput() {
  const [active, setActive] = useState(false);
  const [enabled, setEnabled] = useState(false);
 const [global, setGlobal] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const field = useRef<HTMLTextAreaElement>(null);
  const composing = useRef(false);
  const accepting = useRef(false);
  const queue = useRef<Promise<void>>(Promise.resolve());

  useEffect(() => {
    let stopped = false;
    let timer: ReturnType<typeof setTimeout>;
    async function refresh() {
      try {
        const [opened, captured] = await Promise.all([EvenService.TerminalActive(), EvenService.TerminalGlobalCaptured()]);
        if (stopped) return;
        setActive(opened);
 setGlobal(captured);
        if (!opened || captured) {
          accepting.current = false;
          setEnabled(false);
        }
      } catch {
        if (!stopped) { accepting.current = false; setActive(false); setEnabled(false); }
      } finally {
        if (!stopped) timer = setTimeout(refresh, 300);
      }
    }
    void refresh();
    return () => {
      stopped = true;
      clearTimeout(timer);
      accepting.current = false;
      void queue.current.then(() => EvenService.TerminalInput("disable", "")).catch(() => {});
    };
  }, []);

  const toggle = async (on: boolean) => {
    setBusy(true);
    setError("");
    accepting.current = false;
    try {
      await queue.current;
      await EvenService.TerminalInput(on ? "enable" : "disable", "");
      accepting.current = on;
      setEnabled(on);
    } catch (err) {
      setEnabled(false);
      setError(String(err));
    } finally {
      setBusy(false);
    }
  };

  useEffect(() => {
    if (enabled && !busy) field.current?.focus();
  }, [enabled, busy]);

  const send = (op: "key" | "text", value: string) => {
    if (!accepting.current || !value) return;
    queue.current = queue.current.then(async () => {
      if (!accepting.current) return;
      await EvenService.TerminalInput(op, value);
    }).catch(async (err) => {
      accepting.current = false;
      setEnabled(false);
      setError(String(err));
      await EvenService.TerminalInput("disable", "").catch(() => {});
    });
  };

  if (!active) return null;

  return (
    <div className="terminal-input-panel desktop-card panel-padding">
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-2 font-medium"><Keyboard size={16} /> 终端键盘</span>
        <Toggle label="启用 Termius 输入" checked={enabled} disabled={busy || global} onChange={(on) => void toggle(on)} />
      </div>
      <p className="mt-2 text-detail text-text-muted">{global ? "全局键盘已接管，按 Esc 或 ⌃⇧T 退出。" : "开启后，在下方输入即可操作当前 Termius 会话。"}</p>
      {enabled && (
        <>
          <TextArea
            ref={field}
            className="desktop-textarea mt-3 font-mono"
            rows={2}
            aria-label="Termius 实时键盘输入"
            placeholder="点击此处直接打字…"
            onCompositionStart={() => { composing.current = true; }}
            onCompositionEnd={(event) => {
              composing.current = false;
              send("text", event.currentTarget.value);
              event.currentTarget.value = "";
            }}
            onChange={(event) => {
              if (composing.current) return;
              send("text", event.currentTarget.value);
              event.currentTarget.value = "";
            }}
            onKeyDown={(event) => {
              if (composing.current || event.nativeEvent.isComposing) return;
              const keys: Record<string, string> = {
                Enter: "enter", Backspace: "backspace", Tab: "tab", Escape: "esc",
                ArrowUp: "up", ArrowDown: "down", ArrowLeft: "left", ArrowRight: "right",
              };
              const control = event.ctrlKey && ["c", "d", "u", "l", "z", "r"].includes(event.key.toLowerCase())
                ? `ctrl-${event.key.toLowerCase()}` : undefined;
              const key = control ?? keys[event.key];
              if (key) { event.preventDefault(); send("key", key); }
            }}
          />
          <div className="mt-2 flex flex-wrap gap-2">
            <Button size="sm" variant="secondary" onClick={() => { send("key", "enter"); field.current?.focus(); }}><CornerDownLeft size={14} /> Enter</Button>
            <Button size="sm" variant="secondary" onClick={() => { send("key", "backspace"); field.current?.focus(); }}><Delete size={14} /> 退格</Button>
            <Button size="sm" variant="secondary" onClick={() => { send("key", "ctrl-c"); field.current?.focus(); }}>Ctrl+C</Button>
          </div>
        </>
      )}
      {error && <p className="mt-2 text-detail text-negative" role="alert">{error}</p>}
    </div>
  );
}
