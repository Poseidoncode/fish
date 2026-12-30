// SPDX-License-Identifier: Apache-2.0

// Declarations shared by tray_darwin.go and tray_darwin.m. Keep only
// declarations here: the cgo preamble of a file with //export functions is
// copied into _cgo_export.c, so a definition in it is linked twice.

#import <Cocoa/Cocoa.h>

extern void fishappMenuClicked(int owner, int item);
extern void fishappActivated(int owner);

@interface FishAppTarget : NSObject
@property int owner;
- (void)clicked:(id)sender;
- (void)activated:(id)sender;
@end
