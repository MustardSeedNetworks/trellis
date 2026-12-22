// SPDX-License-Identifier: BUSL-1.1

//go:build darwin && cgo

#import <AppKit/AppKit.h>
#include "_cgo_export.h"

// Set once macOS has asked the application to quit. Main thread only.
static BOOL terminating;

@interface TrellisAppDelegate : NSObject <NSApplicationDelegate>
@end

@implementation TrellisAppDelegate
- (BOOL)applicationShouldHandleReopen:(NSApplication *)app hasVisibleWindows:(BOOL)visible {
    macappReopened();
    return NO;
}

// The daemon drains its connections first; a logout waits for that, as it does
// for any application still saving. macapp_stop gives the answer.
- (NSApplicationTerminateReply)applicationShouldTerminate:(NSApplication *)app {
    terminating = YES;
    macappQuit();
    return NSTerminateLater;
}
@end

void macapp_run(void) {
    @autoreleasepool {
        static TrellisAppDelegate *delegate;
        delegate = [TrellisAppDelegate new];
        [NSApplication sharedApplication].delegate = delegate;
        [NSApp run];
    }
}

void macapp_stop(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (terminating) {
            [NSApp replyToApplicationShouldTerminate:YES]; // exits
        }
        [NSApp stop:nil];
        // stop: takes effect after the next event, and none may come.
        [NSApp postEvent:[NSEvent otherEventWithType:NSEventTypeApplicationDefined
                                            location:NSZeroPoint
                                       modifierFlags:0
                                           timestamp:0
                                        windowNumber:0
                                             context:nil
                                             subtype:0
                                               data1:0
                                               data2:0]
                 atStart:YES];
    });
}
