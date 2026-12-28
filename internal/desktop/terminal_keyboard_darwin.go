//go:build darwin && !ios && cgo

package desktop

/*
#cgo CFLAGS: -x objective-c -std=gnu11 -fobjc-arc
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation -framework Cocoa
#include <ApplicationServices/ApplicationServices.h>
#include <stdbool.h>

extern void goTerminalKeyboardEvent(int kind, char *value);

extern bool terminalKeyboardCaptured(void);
extern bool terminalKeyboardPanelReady(void);
extern bool terminalKeyboardComposing(void);
extern bool terminalBeginKeyboardCapture(void);
extern void terminalEndKeyboardCapture(void);
extern void terminalTrackFrontmostApplication(void);

static CFMachPortRef keyTap = NULL;
static CFRunLoopSourceRef keySource = NULL;
static bool suppressed[128];

static CGEventRef onKeyboardEvent(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *refcon) {
    if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
        terminalEndKeyboardCapture();
        goTerminalKeyboardEvent(0, NULL);
        if (keyTap) CGEventTapEnable(keyTap, true);
        return event;
    }
    CGKeyCode key = (CGKeyCode)CGEventGetIntegerValueField(event, kCGKeyboardEventKeycode);
    if (type == kCGEventKeyUp) {
        if (key < 128 && suppressed[key]) {
            suppressed[key] = false;
            return NULL;
        }
        return event;
    }
    if (type != kCGEventKeyDown) return event;
    CGEventFlags flags = CGEventGetFlags(event);
    CGEventFlags modifiers = flags & (kCGEventFlagMaskControl | kCGEventFlagMaskAlternate |
                                       kCGEventFlagMaskCommand | kCGEventFlagMaskShift);
    bool repeat = CGEventGetIntegerValueField(event, kCGKeyboardEventAutorepeat) != 0;
    // Control-Shift-T works regardless of which app has focus.
    if (key == 17 && modifiers == (kCGEventFlagMaskControl | kCGEventFlagMaskShift)) {
        if (key < 128) suppressed[key] = true;
        if (!repeat) {
            bool wasCaptured = terminalKeyboardCaptured();
            if (wasCaptured) terminalEndKeyboardCapture();
            goTerminalKeyboardEvent(wasCaptured ? 4 : 1, NULL);
        }
        return NULL;
    }
    if (!terminalKeyboardCaptured()) return event;
    // The focused native text view receives real key events, allowing the
    // system input method to compose and commit Chinese text. Only the
    // global shortcut and emergency Escape remain intercepted here.
    if (key == 53 && !terminalKeyboardComposing()) {
        if (key < 128) suppressed[key] = true;
        terminalEndKeyboardCapture();
        goTerminalKeyboardEvent(4, NULL);
        return NULL;
    }
    // Preserve terminal capture for application shortcuts like Cmd+Q/W,
    // while allowing paste, system input-source switching and app switching.
    if ((flags & kCGEventFlagMaskCommand) && key != 9 && key != 49 && key != 48 && key != 53) {
        if (key < 128) suppressed[key] = true;
        return NULL;
    }
    // Do not leak keys to the previous application during panel activation.
    if (!terminalKeyboardPanelReady()) {
        if (key < 128) suppressed[key] = true;
        return NULL;
    }
    return event;
}

static bool accessibilityTrusted(bool prompt) {
    if (!prompt) return AXIsProcessTrusted();
    const void *keys[] = {kAXTrustedCheckOptionPrompt};
    const void *values[] = {kCFBooleanTrue};
    CFDictionaryRef options = CFDictionaryCreate(NULL, keys, values, 1,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    bool trusted = AXIsProcessTrustedWithOptions(options);
    CFRelease(options);
    return trusted;
}

static bool createKeyboardTap(void) {
    keyTap = CGEventTapCreate(kCGSessionEventTap, kCGHeadInsertEventTap, kCGEventTapOptionDefault,
        CGEventMaskBit(kCGEventKeyDown) | CGEventMaskBit(kCGEventKeyUp), onKeyboardEvent, NULL);
    if (!keyTap) return false;
    keySource = CFMachPortCreateRunLoopSource(NULL, keyTap, 0);
    if (!keySource) {
        CFRelease(keyTap);
        keyTap = NULL;
        return false;
    }
    CFRunLoopAddSource(CFRunLoopGetCurrent(), keySource, kCFRunLoopCommonModes);
    CGEventTapEnable(keyTap, true);
    return true;
}

static void runKeyboardTap(void) {
    CFRunLoopRun();
    terminalEndKeyboardCapture();
    CFRunLoopRemoveSource(CFRunLoopGetCurrent(), keySource, kCFRunLoopCommonModes);
    CFRelease(keySource);
    CFRelease(keyTap);
    keySource = NULL;
    keyTap = NULL;
}
*/
import "C"

import (
	"errors"
	"runtime"
	"sync"
)

var keyboardTapMu sync.Mutex
var keyboardTapRunning bool

func startKeyboardTap(prompt bool) error {
	C.terminalTrackFrontmostApplication()
	keyboardTapMu.Lock()
	defer keyboardTapMu.Unlock()
	if keyboardTapRunning {
		return nil
	}
	if !bool(C.accessibilityTrusted(C.bool(prompt))) {
		return errors.New("请在系统设置 → 辅助功能授权 Even Glasses 后重试")
	}
	ready := make(chan bool, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		ok := bool(C.createKeyboardTap())
		ready <- ok
		if ok {
			C.runKeyboardTap()
			keyboardTapMu.Lock()
			keyboardTapRunning = false
			keyboardTapMu.Unlock()
		}
	}()
	if !<-ready {
		return errors.New("无法开启键盘监听，请检查辅助功能和输入监控权限")
	}
	keyboardTapRunning = true
	return nil
}

func beginKeyboardCapture() bool { return bool(C.terminalBeginKeyboardCapture()) }
func setKeyboardCaptured(value bool) {
	if value {
		_ = beginKeyboardCapture()
	} else {
		C.terminalEndKeyboardCapture()
	}
}
func keyboardCaptured() bool { return bool(C.terminalKeyboardCaptured()) }

//export goTerminalKeyboardEvent
func goTerminalKeyboardEvent(kind C.int, value *C.char) {
	k := keyboardController.Load()
	if k == nil {
		return
	}
	switch kind {
	case 0:
		k.stop()
	case 1:
		k.toggle()
	case 2:
		k.submit(terminalKey{op: "key", value: C.GoString(value)})
	case 3:
		k.submit(terminalKey{op: "text", value: C.GoString(value)})
	case 4:
		k.exit()
	case 5:
		k.setMessage("无法获取原生输入焦点")
		k.stop()
	}
}
