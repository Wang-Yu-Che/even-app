package desktop

import (
	"context"
	"errors"
	"log"
	"sync/atomic"
	"time"

	terminalapp "even-glasses/miniapps/terminal"
)

type keyboardAction uint8

const (
	keyboardToggle keyboardAction = iota
	keyboardStop
	keyboardExit
)

type terminalKey struct {
	op    string
	value string
}

// The event tap never waits on a terminal or BLE write. It only enqueues
// keystrokes while capture is explicitly enabled.
type terminalKeyboard struct {
	service *EvenService
	control chan keyboardAction
	keys    chan terminalKey
	message atomic.Pointer[string]
}

var keyboardController atomic.Pointer[terminalKeyboard]

func newTerminalKeyboard(service *EvenService) *terminalKeyboard {
	k := &terminalKeyboard{
		service: service,
		control: make(chan keyboardAction, 8),
		keys:    make(chan terminalKey, 128),
	}
	keyboardController.Store(k)
	return k
}

func (k *terminalKeyboard) setMessage(message string) {
	k.message.Store(&message)
}

func (k *terminalKeyboard) status() string {
	if message := k.message.Load(); message != nil {
		return *message
	}
	return ""
}

func (k *terminalKeyboard) toggle() {
	if keyboardCaptured() {
		k.exit()
		return
	}
	select {
	case k.control <- keyboardToggle:
	default:
	}
}

func (k *terminalKeyboard) stop() {
	setKeyboardCaptured(false)
	select {
	case k.control <- keyboardStop:
	default:
	}
}

func (k *terminalKeyboard) exit() {
	setKeyboardCaptured(false)
	select {
	case k.control <- keyboardExit:
	default:
		// Even if a key write is stalled, Cancel stops the current worker.
		go k.closeTerminal()
	}
}

func (k *terminalKeyboard) closeTerminal() {
	if err := k.service.closeTerminalFromDesktop(); err != nil {
		log.Printf("[terminal-keyboard] close: %v", err)
		k.setMessage("退出终端失败：" + err.Error())
	}
}

func (k *terminalKeyboard) submit(key terminalKey) {
	if !keyboardCaptured() {
		return
	}
	select {
	case k.keys <- key:
	default:
		k.setMessage("输入过快，键盘已恢复")
		k.stop()
	}
}

func (k *terminalKeyboard) run(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	defer setKeyboardCaptured(false)
	var session *terminalapp.InputSession
	release := func() {
		setKeyboardCaptured(false)
		if session != nil {
			old := session
			session = nil
			_ = old.Input("disable", "")
		}
		for {
			select {
			case <-k.keys:
			default:
				return
			}
		}
	}
	for {
		select {
		case <-ctx.Done():
			return
		case action := <-k.control:
			if action == keyboardExit {
				k.closeTerminal()
				release()
				continue
			}
			if action == keyboardStop || session != nil {
				release()
				continue
			}
			k.setMessage("正在打开终端…")
			if err := startKeyboardTap(true); err != nil {
				k.setMessage(err.Error())
				continue
			}
			opened, err := k.open(ctx)
			if err != nil {
				k.setMessage(err.Error())
				continue
			}
			session = opened
			if !session.Active() {
				release()
				continue
			}
			k.setMessage("")
			if !beginKeyboardCapture() {
				k.setMessage("无法获取原生输入焦点")
				release()
				continue
			}
			if !session.Active() {
				release()
			}
		case key := <-k.keys:
			if !session.Active() || !keyboardCaptured() {
				continue
			}
			if err := session.Input(key.op, key.value); err != nil {
				log.Printf("[terminal-keyboard] %v", err)
				k.setMessage("终端输入已停止：" + err.Error())
				release()
			}
		case <-ticker.C:
			if session != nil && (!keyboardCaptured() || !session.Active()) {
				release()
			}
		}
	}
}

func (k *terminalKeyboard) open(ctx context.Context) (*terminalapp.InputSession, error) {
	if err := k.service.openTerminalFromDesktop(); err != nil {
		return nil, err
	}
	deadline := time.NewTimer(8 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		if !k.service.TerminalActive() {
			return nil, errors.New("眼镜终端已退出")
		}
		if session := k.service.terminalApp.InputSession(); session.Active() {
			if err := session.Input("enable", ""); err != nil {
				return nil, err
			}
			return session, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline.C:
			return nil, errors.New("Termius 连接超时")
		case <-ticker.C:
		}
	}
}
