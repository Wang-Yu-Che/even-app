//go:build darwin && !ios && cgo

package main

/*
#cgo CFLAGS: -x objective-c -std=gnu11
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation
#include <ApplicationServices/ApplicationServices.h>
#include <stdatomic.h>
#include <stdbool.h>

extern void goTerminalKeyboardEvent(int kind, char *value);

static _Atomic(bool) captured = false;
static CFMachPortRef keyTap = NULL;
static CFRunLoopSourceRef keySource = NULL;
static bool suppressed[128];

static bool keyboardCaptured(void) {
    return atomic_load(&captured);
}

static void setKeyboardCapture(bool value) {
    atomic_store(&captured, value);
}

static const char *specialKey(CGKeyCode key, CGEventFlags flags) {
    if (flags & kCGEventFlagMaskControl) {
        switch (key) {
            case 0: return "ctrl-a";
            case 11: return "ctrl-b";
            case 8: return "ctrl-c";
            case 2: return "ctrl-d";
            case 14: return "ctrl-e";
            case 3: return "ctrl-f";
            case 4: return "ctrl-h";
            case 40: return "ctrl-k";
            case 32: return "ctrl-u";
            case 37: return "ctrl-l";
            case 45: return "ctrl-n";
            case 35: return "ctrl-p";
            case 17: return "ctrl-t";
            case 13: return "ctrl-w";
            case 6: return "ctrl-z";
            case 15: return "ctrl-r";
            default: return NULL;
        }
    }
    switch (key) {
        case 36: case 76: return "enter";
        case 48: return "tab";
        case 51: return "backspace";
        case 117: return "delete";
        case 115: return "home";
        case 119: return "end";
        case 116: return "pageup";
        case 121: return "pagedown";
        case 123: return "left";
        case 124: return "right";
        case 125: return "down";
        case 126: return "up";
        default: return NULL;
    }
}

static CGEventRef onKeyboardEvent(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *refcon) {
    if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
        setKeyboardCapture(false);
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
            bool wasCaptured = atomic_exchange(&captured, false);
            goTerminalKeyboardEvent(wasCaptured ? 4 : 1, NULL);
        }
        return NULL;
    }
    if (!keyboardCaptured()) return event;
    if (key < 128) suppressed[key] = true;
    // Escape must always restore normal keyboard input immediately.
    if (key == 53) {
        setKeyboardCapture(false);
        goTerminalKeyboardEvent(4, NULL);
        return NULL;
    }
    const char *special = specialKey(key, flags);
    if (special) {
        goTerminalKeyboardEvent(2, (char *)special);
        return NULL;
    }
    if (!(flags & (kCGEventFlagMaskCommand | kCGEventFlagMaskControl))) {
        UniChar chars[64];
        UniCharCount count = 0;
        CGEventKeyboardGetUnicodeString(event, 64, &count, chars);
        if (count > 0) {
            CFStringRef string = CFStringCreateWithCharacters(NULL, chars, count);
            char utf8[256];
            if (string && CFStringGetCString(string, utf8, sizeof(utf8), kCFStringEncodingUTF8)) {
                goTerminalKeyboardEvent(3, utf8);
            }
            if (string) CFRelease(string);
        }
    }
    return NULL;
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
    setKeyboardCapture(false);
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

func setKeyboardCaptured(value bool) { C.setKeyboardCapture(C.bool(value)) }
func keyboardCaptured() bool         { return bool(C.keyboardCaptured()) }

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
	}
}
