// Run on macOS:
// clang -fobjc-arc -framework Cocoa -framework ApplicationServices scripts/test-terminal-ime.m -o /tmp/even-ime-test && /tmp/even-ime-test
#import "../terminal_input_darwin.m"
#include <assert.h>

static NSMutableArray<NSString *> *events;

void goTerminalKeyboardEvent(int kind, char *value) {
    if (value) {
        [events addObject:[NSString stringWithFormat:@"%d:%@", kind, [NSString stringWithUTF8String:value]]];
    }
}

int main(void) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        events = [NSMutableArray array];
        createInputPanel();
        assert(inputPanel.canBecomeKeyWindow && inputPanel.ignoresMouseEvents);
        assert([inputPanel makeFirstResponder:inputView]);
        EvenTerminalTextView *view = [[EvenTerminalTextView alloc] initWithFrame:NSMakeRect(0, 0, 320, 32)];
        atomic_store(&captured, true);
        atomic_store(&panelReady, true);

        [view setMarkedText:@"nihao" selectedRange:NSMakeRange(5, 0) replacementRange:NSMakeRange(NSNotFound, 0)];
        assert(view.hasMarkedText);
        assert(terminalKeyboardComposing());
        assert(events.count == 0);
        [view insertText:@"你好" replacementRange:NSMakeRange(NSNotFound, 0)];
        assert(events.count == 1);
        assert([events[0] isEqualToString:@"3:你好"]);
        assert(!terminalKeyboardComposing());
        assert(view.string.length == 0);

        [view setMarkedText:@"中文" selectedRange:NSMakeRange(2, 0) replacementRange:NSMakeRange(NSNotFound, 0)];
        assert(events.count == 1);
        [view unmarkText];
        assert(events.count == 2);
        assert([events[1] isEqualToString:@"3:中文"]);

        [view setMarkedText:@"取消" selectedRange:NSMakeRange(2, 0) replacementRange:NSMakeRange(NSNotFound, 0)];
        [view resetInput];
        assert(events.count == 2);

        [view insertText:@"ls" replacementRange:NSMakeRange(NSNotFound, 0)];
        [view doCommandBySelector:@selector(insertNewline:)];
        [view doCommandBySelector:@selector(deleteBackward:)];
        [view doCommandBySelector:@selector(insertTab:)];
        assert(events.count == 6);
        assert([events[2] isEqualToString:@"3:ls"]);
        assert([events[3] isEqualToString:@"2:enter"]);
        assert([events[4] isEqualToString:@"2:backspace"]);
        assert([events[5] isEqualToString:@"2:tab"]);
        NSEvent *letter = [NSEvent keyEventWithType:NSEventTypeKeyDown location:NSZeroPoint modifierFlags:0
            timestamp:0 windowNumber:0 context:nil characters:@"a" charactersIgnoringModifiers:@"a" isARepeat:NO keyCode:0];
        [view keyDown:letter];
        assert(events.count == 7);
        assert([events[6] isEqualToString:@"3:a"]);
        NSEvent *enter = [NSEvent keyEventWithType:NSEventTypeKeyDown location:NSZeroPoint modifierFlags:0
            timestamp:0 windowNumber:0 context:nil characters:@"\r" charactersIgnoringModifiers:@"\r" isARepeat:NO keyCode:36];
        [view keyDown:enter];
        assert(events.count == 8);
        assert([events[7] isEqualToString:@"2:enter"]);
        NSLog(@"Native input composition, commit, cancellation and terminal keys verified");
    }
    return 0;
}
