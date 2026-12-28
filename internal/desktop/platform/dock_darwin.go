//go:build darwin && !ios && cgo

package platform

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

static void setDockVisible(bool visible) {
    void (^change)(void) = ^{
        [NSApp setActivationPolicy:visible ? NSApplicationActivationPolicyRegular
                                           : NSApplicationActivationPolicyAccessory];
        if (visible) {
            if (@available(macOS 14.0, *)) {
                [NSApp activate];
            } else {
                [NSApp activateIgnoringOtherApps:YES];
            }
        }
    };
    // AppKit calls the window-close hook on its main thread.
    if ([NSThread isMainThread]) {
        change();
    } else {
        dispatch_sync(dispatch_get_main_queue(), change);
    }
}
*/
import "C"

func SetDockVisible(visible bool) {
	C.setDockVisible(C.bool(visible))
}
