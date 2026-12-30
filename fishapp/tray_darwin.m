// SPDX-License-Identifier: Apache-2.0

#import "tray_darwin.h"

@implementation FishAppTarget
- (void)clicked:(id)sender {
	fishappMenuClicked(self.owner, (int)[sender tag]);
}
- (void)activated:(id)sender {
	fishappActivated(self.owner);
}
@end
