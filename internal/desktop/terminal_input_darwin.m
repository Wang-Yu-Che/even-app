//go:build darwin && !ios && cgo

#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>
#include <stdatomic.h>
#include <stdbool.h>

// Preserve forced focus restoration on systems before cooperative activation.
static void restoreLegacyFocus(NSRunningApplication *app) API_DEPRECATED("Use cooperative activation", macos(10.6, 14.0)) {
    [app activateWithOptions:NSApplicationActivateIgnoringOtherApps];
}

extern void goTerminalKeyboardEvent(int kind, char *value);

static _Atomic(bool) captured = false;
static _Atomic(bool) panelReady = false;
static _Atomic(bool) composing = false;
static _Atomic(unsigned int) generation = 0;

bool terminalKeyboardCaptured(void) { return atomic_load(&captured); }
bool terminalKeyboardPanelReady(void) { return atomic_load(&panelReady); }
bool terminalKeyboardComposing(void) { return atomic_load(&composing); }

static void emitKey(const char *key) {
    if (terminalKeyboardCaptured() && terminalKeyboardPanelReady() && key) {
        goTerminalKeyboardEvent(2, (char *)key);
    }
}

static void emitText(NSString *text) {
    if (terminalKeyboardCaptured() && terminalKeyboardPanelReady() && text.length > 0) {
        if ([text isEqualToString:@"\n"] || [text isEqualToString:@"\r"]) {
            emitKey("enter");
        } else if ([text isEqualToString:@"\t"]) {
            emitKey("tab");
        } else {
            const char *utf8 = text.UTF8String;
            if (utf8) goTerminalKeyboardEvent(3, (char *)utf8);
        }
    }
}

static const char *specialKey(unsigned short key, NSEventModifierFlags flags) {
    if (flags & NSEventModifierFlagControl) {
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

@interface EvenTerminalTextView : NSTextView {
    BOOL changingText;
}
- (void)resetInput;
@end

@implementation EvenTerminalTextView

- (void)updateCompositionAppearance {
    BOOL marked = self.hasMarkedText;
    atomic_store(&composing, marked);
    self.drawsBackground = marked;
    self.insertionPointColor = marked ? NSColor.labelColor : NSColor.clearColor;
    [self setNeedsDisplay:YES];
}

- (void)clearCommittedText {
    // The view is only an input-method client; the actual editing buffer
    // lives in Termius. Clear the local committed text between input events.
    BOOL previous = changingText;
    changingText = YES;
    [self setString:@""];
    [self setSelectedRange:NSMakeRange(0, 0)];
    changingText = previous;
    [self updateCompositionAppearance];
}

- (void)resetInput {
    changingText = YES;
    [self.inputContext discardMarkedText];
    [super unmarkText];
    [self clearCommittedText];
    changingText = NO;
}

- (void)setMarkedText:(id)string selectedRange:(NSRange)selectedRange replacementRange:(NSRange)replacementRange {
    BOOL previous = changingText;
    changingText = YES;
    [super setMarkedText:string selectedRange:selectedRange replacementRange:replacementRange];
    changingText = previous;
    [self updateCompositionAppearance];
}

- (void)insertText:(id)string replacementRange:(NSRange)replacementRange {
    NSString *text = [string isKindOfClass:[NSAttributedString class]] ? [string string] : string;
    NSString *committed = [text copy];
    BOOL previous = changingText;
    changingText = YES;
    [super insertText:string replacementRange:replacementRange];
    changingText = previous;
    if (!previous) {
        emitText(committed);
        [self clearCommittedText];
    }
}

- (void)unmarkText {
    // Some input methods commit by unmarking the composition rather than
    // calling insertText. Suppress nested calls while insertText is committing.
    NSString *committed = nil;
    if (!changingText && self.hasMarkedText) {
        NSRange marked = self.markedRange;
        if (NSMaxRange(marked) <= self.string.length) {
            committed = [[self.string substringWithRange:marked] copy];
        }
    }
    BOOL previous = changingText;
    changingText = YES;
    [super unmarkText];
    changingText = previous;
    if (committed) {
        emitText(committed);
        [self clearCommittedText];
    }
    [self updateCompositionAppearance];
}

- (void)paste:(id)sender {
    NSString *text = [NSPasteboard.generalPasteboard stringForType:NSPasteboardTypeString];
    if (text.length) [self insertText:text replacementRange:NSMakeRange(NSNotFound, 0)];
}

- (void)pasteAsPlainText:(id)sender {
    [self paste:sender];
}

- (void)keyDown:(NSEvent *)event {
    if (!terminalKeyboardCaptured()) return;
    // While composing, AppKit and the input method own space, arrows,
    // backspace, Tab, Return and Escape for candidate handling.
    if (self.hasMarkedText) {
        // Escape cancels an active candidate. If the input method unmarks
        // while cancelling, it must not turn that candidate into terminal input.
        BOOL previous = changingText;
        if (event.keyCode == 53) changingText = YES;
        [super keyDown:event];
        changingText = previous;
        if (event.keyCode == 53 && !self.hasMarkedText) [self clearCommittedText];
        return;
    }
    const char *key = specialKey(event.keyCode, event.modifierFlags);
    if (key) {
        if (event.modifierFlags & NSEventModifierFlagControl) {
            emitKey(key);
        } else if (![self.inputContext handleEvent:event]) {
            emitKey(key);
        }
        return;
    }
    [super keyDown:event];
}

- (void)doCommandBySelector:(SEL)selector {
    if (self.hasMarkedText) {
        [super doCommandBySelector:selector];
        return;
    }
    const char *key = NULL;
    if (selector == @selector(insertNewline:) || selector == @selector(insertLineBreak:) ||
        selector == @selector(insertNewlineIgnoringFieldEditor:)) key = "enter";
    else if (selector == @selector(insertTab:) || selector == @selector(insertTabIgnoringFieldEditor:) ||
             selector == @selector(insertBacktab:)) key = "tab";
    else if (selector == @selector(deleteBackward:)) key = "backspace";
    else if (selector == @selector(deleteForward:)) key = "delete";
    else if (selector == @selector(moveLeft:)) key = "left";
    else if (selector == @selector(moveRight:)) key = "right";
    else if (selector == @selector(moveUp:)) key = "up";
    else if (selector == @selector(moveDown:)) key = "down";
    else if (selector == @selector(moveToBeginningOfLine:) || selector == @selector(moveToBeginningOfDocument:)) key = "home";
    else if (selector == @selector(moveToEndOfLine:) || selector == @selector(moveToEndOfDocument:)) key = "end";
    else if (selector == @selector(pageUp:) || selector == @selector(scrollPageUp:)) key = "pageup";
    else if (selector == @selector(pageDown:) || selector == @selector(scrollPageDown:)) key = "pagedown";
    if (key) emitKey(key);
    else [super doCommandBySelector:selector];
}
@end

void terminalEndKeyboardCapture(void);

@interface EvenTerminalInputPanel : NSPanel <NSWindowDelegate>
@end

@implementation EvenTerminalInputPanel
- (BOOL)canBecomeKeyWindow { return YES; }
- (BOOL)canBecomeMainWindow { return NO; }
- (void)windowDidBecomeKey:(NSNotification *)notification {
    atomic_store(&panelReady, terminalKeyboardCaptured());
}
- (void)windowDidResignKey:(NSNotification *)notification {
    if (terminalKeyboardCaptured() && terminalKeyboardPanelReady()) {
        terminalEndKeyboardCapture();
        goTerminalKeyboardEvent(4, NULL);
    }
}
@end

static EvenTerminalInputPanel *inputPanel;
static EvenTerminalTextView *inputView;
static NSRunningApplication *previousApplication;
static NSRunningApplication *lastExternalApplication;
static NSWindow *previousKeyWindow;
static id activationObserver;
static id deactivationObserver;

static void rememberExternalApplication(NSRunningApplication *application) {
    if (application && application.processIdentifier != NSProcessInfo.processInfo.processIdentifier) {
        lastExternalApplication = application;
    }
}

void terminalTrackFrontmostApplication(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (activationObserver) return;
        NSWorkspace *workspace = NSWorkspace.sharedWorkspace;
        rememberExternalApplication(workspace.frontmostApplication);
        activationObserver = [workspace.notificationCenter addObserverForName:NSWorkspaceDidActivateApplicationNotification
            object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *notification) {
                rememberExternalApplication(notification.userInfo[NSWorkspaceApplicationKey]);
            }];
        deactivationObserver = [NSNotificationCenter.defaultCenter addObserverForName:NSApplicationDidResignActiveNotification
            object:NSApp queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *notification) {
                if (terminalKeyboardCaptured() && terminalKeyboardPanelReady()) {
                    terminalEndKeyboardCapture();
                    goTerminalKeyboardEvent(4, NULL);
                }
            }];
    });
}

static void createInputPanel(void) {
    if (inputPanel) return;
    NSRect frame = NSMakeRect(0, 0, 320, 32);
    inputPanel = [[EvenTerminalInputPanel alloc] initWithContentRect:frame
        styleMask:NSWindowStyleMaskBorderless backing:NSBackingStoreBuffered defer:NO];
    inputPanel.delegate = inputPanel;
    inputPanel.opaque = NO;
    inputPanel.backgroundColor = NSColor.clearColor;
    inputPanel.hasShadow = NO;
    inputPanel.level = NSFloatingWindowLevel;
    inputPanel.collectionBehavior = NSWindowCollectionBehaviorMoveToActiveSpace | NSWindowCollectionBehaviorFullScreenAuxiliary;
    inputPanel.floatingPanel = YES;
    inputPanel.becomesKeyOnlyIfNeeded = NO;
    inputPanel.hidesOnDeactivate = NO;
    inputPanel.ignoresMouseEvents = YES;
    inputPanel.releasedWhenClosed = NO;

    inputView = [[EvenTerminalTextView alloc] initWithFrame:frame];
    inputView.font = [NSFont systemFontOfSize:15];
    inputView.textColor = NSColor.labelColor;
    inputView.backgroundColor = NSColor.windowBackgroundColor;
    inputView.textContainerInset = NSMakeSize(5, 5);
    inputView.drawsBackground = NO;
    inputView.richText = NO;
    inputView.automaticTextCompletionEnabled = NO;
    inputView.automaticQuoteSubstitutionEnabled = NO;
    inputView.automaticDashSubstitutionEnabled = NO;
    inputView.automaticTextReplacementEnabled = NO;
    inputView.automaticSpellingCorrectionEnabled = NO;
    inputView.smartInsertDeleteEnabled = NO;
    inputView.horizontallyResizable = NO;
    inputView.verticallyResizable = NO;
    inputPanel.contentView = inputView;
}

static void positionInputPanel(void) {
    NSScreen *screen = NSScreen.mainScreen;
    NSPoint mouse = NSEvent.mouseLocation;
    for (NSScreen *candidate in NSScreen.screens) {
        if (NSPointInRect(mouse, candidate.frame)) {
            screen = candidate;
            break;
        }
    }
    NSRect visible = screen.visibleFrame;
    NSSize size = inputPanel.frame.size;
    [inputPanel setFrameOrigin:NSMakePoint(NSMidX(visible) - size.width / 2, NSMaxY(visible) - size.height - 8)];
}

bool terminalBeginKeyboardCapture(void) {
    __block BOOL ok = NO;
    void (^show)(void) = ^{
        if (terminalKeyboardCaptured()) {
            ok = YES;
            return;
        }
        createInputPanel();
        if (!inputPanel || !inputView) return;
        previousApplication = NSWorkspace.sharedWorkspace.frontmostApplication;
        previousKeyWindow = NSApp.keyWindow;
        if (previousApplication.processIdentifier == NSProcessInfo.processInfo.processIdentifier &&
            !previousKeyWindow.visible && lastExternalApplication && !lastExternalApplication.terminated) {
            previousApplication = lastExternalApplication;
        }
        [inputView resetInput];
        positionInputPanel();
        unsigned int token = atomic_fetch_add(&generation, 1) + 1;
        atomic_store(&panelReady, false);
        atomic_store(&captured, true);
        [inputPanel makeFirstResponder:inputView];
        [inputPanel makeKeyAndOrderFront:nil];
        if (@available(macOS 14.0, *)) {
            [NSApp activate];
        } else {
            [NSApp activateIgnoringOtherApps:YES];
        }
        [inputPanel makeKeyWindow];
        atomic_store(&panelReady, inputPanel.keyWindow);
        // Activation may finish asynchronously. If macOS refuses it, fail
        // open rather than swallowing the user's keyboard indefinitely.
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW, NSEC_PER_SEC), dispatch_get_main_queue(), ^{
            if (token == atomic_load(&generation) && terminalKeyboardCaptured() && !terminalKeyboardPanelReady()) {
                terminalEndKeyboardCapture();
                goTerminalKeyboardEvent(5, NULL);
            }
        });
        ok = YES;
    };
    if (NSThread.isMainThread) show();
    else dispatch_sync(dispatch_get_main_queue(), show);
    return ok;
}

void terminalEndKeyboardCapture(void) {
    bool wasCaptured = atomic_exchange(&captured, false);
    atomic_store(&panelReady, false);
    atomic_store(&composing, false);
    if (!wasCaptured) return;
    unsigned int token = atomic_fetch_add(&generation, 1) + 1;
    dispatch_async(dispatch_get_main_queue(), ^{
        if (token != atomic_load(&generation) || terminalKeyboardCaptured()) return;
        // Only restore focus if the input panel still owns it. A mouse click
        // that already switched applications must keep the user's new focus.
        BOOL restoreFocus = inputPanel.keyWindow && NSApp.active;
        [inputView resetInput];
        [inputPanel orderOut:nil];
        if (restoreFocus) {
            if (previousApplication && previousApplication.processIdentifier != NSProcessInfo.processInfo.processIdentifier &&
                !previousApplication.terminated) {
                if (@available(macOS 14.0, *)) {
                    [NSApp yieldActivationToApplication:previousApplication];
                    [previousApplication activateFromApplication:NSRunningApplication.currentApplication options:0];
                } else {
                    restoreLegacyFocus(previousApplication);
                }
            } else if (previousKeyWindow.visible) {
                [previousKeyWindow makeKeyWindow];
            }
        }
        previousApplication = nil;
        previousKeyWindow = nil;
    });
}
