// SPDX-License-Identifier: Apache-2.0

package fishapp

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa

#import <Cocoa/Cocoa.h>
#include <stdlib.h>

extern void fishappMenuClicked(int owner, int item);
extern void fishappActivated(int owner);

@interface FishAppTarget : NSObject
@property int owner;
- (void)clicked:(id)sender;
- (void)activated:(id)sender;
@end

@implementation FishAppTarget
- (void)clicked:(id)sender {
	fishappMenuClicked(self.owner, (int)[sender tag]);
}
- (void)activated:(id)sender {
	fishappActivated(self.owner);
}
@end

static NSMutableDictionary<NSNumber *, NSStatusItem *> *fishappItems;
static NSMutableDictionary<NSNumber *, FishAppTarget *> *fishappTargets;

// fishappRun runs block on the main thread, where AppKit must be used.
static void fishappRun(dispatch_block_t block) {
	if ([NSThread isMainThread]) {
		block();
	} else {
		dispatch_async(dispatch_get_main_queue(), block);
	}
}

static FishAppTarget *fishappTarget(int owner) {
	if (fishappTargets == nil) {
		fishappTargets = [NSMutableDictionary dictionary];
	}
	FishAppTarget *t = fishappTargets[@(owner)];
	if (t == nil) {
		t = [FishAppTarget new];
		t.owner = owner;
		fishappTargets[@(owner)] = t;
	}
	return t;
}

// fishappBuildMenu makes an NSMenu from the JSON list of items that Go
// sends: id, parent, label, sep, disabled, checkable, checked, key, sub.
// Items come parents first, so a submenu exists before its items.
static NSMenu *fishappBuildMenu(NSArray *items, FishAppTarget *target, NSString *title) {
	NSMenu *root = [[NSMenu alloc] initWithTitle:title];
	[root setAutoenablesItems:NO];
	NSMutableDictionary<NSNumber *, NSMenu *> *menus = [NSMutableDictionary dictionary];
	menus[@0] = root;
	for (NSDictionary *it in items) {
		NSMenu *parent = menus[it[@"parent"]];
		if (parent == nil) {
			continue;
		}
		if ([it[@"sep"] boolValue]) {
			[parent addItem:[NSMenuItem separatorItem]];
			continue;
		}
		NSMenuItem *mi = [[NSMenuItem alloc] initWithTitle:it[@"label"] action:@selector(clicked:) keyEquivalent:it[@"key"]];
		[mi setTarget:target];
		[mi setTag:[it[@"id"] integerValue]];
		[mi setEnabled:![it[@"disabled"] boolValue]];
		if ([it[@"checkable"] boolValue]) {
			[mi setState:[it[@"checked"] boolValue] ? NSControlStateValueOn : NSControlStateValueOff];
		}
		if ([it[@"sub"] boolValue]) {
			NSMenu *sub = [[NSMenu alloc] initWithTitle:it[@"label"]];
			[sub setAutoenablesItems:NO];
			[mi setSubmenu:sub];
			menus[it[@"id"]] = sub;
		}
		[parent addItem:mi];
	}
	return root;
}

static NSArray *fishappParse(const char *json) {
	NSData *d = [[NSString stringWithUTF8String:json] dataUsingEncoding:NSUTF8StringEncoding];
	NSArray *a = [NSJSONSerialization JSONObjectWithData:d options:0 error:nil];
	return [a isKindOfClass:[NSArray class]] ? a : @[];
}

static void fishappTraySet(int owner, const void *png, int pngLen, int tmpl, const char *tooltip, const char *menuJSON, int hasMenu) {
	// Copy everything before going to the main thread; Go frees it.
	NSData *image = png ? [NSData dataWithBytes:png length:pngLen] : nil;
	NSString *tip = tooltip ? [NSString stringWithUTF8String:tooltip] : nil;
	NSArray *items = menuJSON ? fishappParse(menuJSON) : nil;
	fishappRun(^{
		if (fishappItems == nil) {
			fishappItems = [NSMutableDictionary dictionary];
		}
		NSStatusItem *si = fishappItems[@(owner)];
		if (si == nil) {
			si = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
			fishappItems[@(owner)] = si;
		}
		FishAppTarget *target = fishappTarget(owner);
		if (image != nil) {
			NSImage *img = [[NSImage alloc] initWithData:image];
			[img setSize:NSMakeSize(18, 18)];
			[img setTemplate:tmpl != 0];
			si.button.image = img;
		}
		if (tip != nil) {
			si.button.toolTip = tip;
		}
		if (items != nil) {
			si.menu = hasMenu ? fishappBuildMenu(items, target, @"") : nil;
			if (!hasMenu) {
				si.button.target = target;
				si.button.action = @selector(activated:);
			}
		}
	});
}

static void fishappTrayClose(int owner) {
	fishappRun(^{
		NSStatusItem *si = fishappItems[@(owner)];
		if (si != nil) {
			[[NSStatusBar systemStatusBar] removeStatusItem:si];
			[fishappItems removeObjectForKey:@(owner)];
		}
	});
}

// fishappSetMainMenu replaces the menu bar: the application menu with
// About, Hide, Hide Others, Show All and Quit, then the program's menus.
static void fishappSetMainMenu(const char *appName, const char *menuJSON) {
	NSString *name = [NSString stringWithUTF8String:appName];
	NSArray *items = fishappParse(menuJSON);
	fishappRun(^{
		FishAppTarget *target = fishappTarget(0);
		NSMenu *bar = [[NSMenu alloc] init];
		NSMenuItem *appItem = [NSMenuItem new];
		NSMenu *appMenu = [[NSMenu alloc] initWithTitle:name];
		[appMenu addItemWithTitle:[@"About " stringByAppendingString:name] action:@selector(orderFrontStandardAboutPanel:) keyEquivalent:@""];
		[appMenu addItem:[NSMenuItem separatorItem]];
		[appMenu addItemWithTitle:[@"Hide " stringByAppendingString:name] action:@selector(hide:) keyEquivalent:@"h"];
		NSMenuItem *others = [appMenu addItemWithTitle:@"Hide Others" action:@selector(hideOtherApplications:) keyEquivalent:@"h"];
		[others setKeyEquivalentModifierMask:NSEventModifierFlagOption | NSEventModifierFlagCommand];
		[appMenu addItemWithTitle:@"Show All" action:@selector(unhideAllApplications:) keyEquivalent:@""];
		[appMenu addItem:[NSMenuItem separatorItem]];
		[appMenu addItemWithTitle:[@"Quit " stringByAppendingString:name] action:@selector(terminate:) keyEquivalent:@"q"];
		[appItem setSubmenu:appMenu];
		[bar addItem:appItem];
		// Top-level items of the program's menu become menus of the bar.
		NSMenu *program = fishappBuildMenu(items, target, @"");
		for (NSMenuItem *top in [program itemArray]) {
			[program removeItem:top];
			if ([top submenu] != nil) {
				[[top submenu] setTitle:[top title]];
			}
			[bar addItem:top];
		}
		[NSApp setMainMenu:bar];
	});
}
*/
import "C"

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"sync"
	"unsafe"
)

// darwinOwners maps an owner number (0: the menu bar, then one per tray
// icon) to what handles its clicks.
var (
	darwinMu     sync.Mutex
	darwinOwners = map[int]*darwinTray{}
	darwinNext   = 1
	menuBarIDs   menuIDs
)

//export fishappMenuClicked
func fishappMenuClicked(owner, item C.int) {
	if owner == 0 {
		menuBarIDs.clicked(int32(item))
		return
	}
	darwinMu.Lock()
	t := darwinOwners[int(owner)]
	darwinMu.Unlock()
	if t != nil {
		t.ids.clicked(int32(item))
	}
}

//export fishappActivated
func fishappActivated(owner C.int) {
	darwinMu.Lock()
	t := darwinOwners[int(owner)]
	darwinMu.Unlock()
	if t != nil && t.opts.OnActivate != nil {
		go t.opts.OnActivate()
	}
}

// menuJSON describes items for fishappBuildMenu, numbering them as
// menuIDs does.
func menuJSON(items []MenuItem, ids *menuIDs) string {
	type entry struct {
		ID        int32  `json:"id"`
		Parent    int32  `json:"parent"`
		Label     string `json:"label"`
		Sep       bool   `json:"sep"`
		Disabled  bool   `json:"disabled"`
		Checkable bool   `json:"checkable"`
		Checked   bool   `json:"checked"`
		Key       string `json:"key"`
		Sub       bool   `json:"sub"`
	}
	var out []entry
	ids.number(items, func(id int32, it *MenuItem, parent int32) {
		out = append(out, entry{id, parent, it.Label, it.Separator, it.Disabled, it.Checkable, it.Checked, it.Shortcut, len(it.Items) > 0})
	})
	b, _ := json.Marshal(out)
	if out == nil {
		b = []byte("[]")
	}
	return string(b)
}

type darwinTray struct {
	owner int
	opts  TrayOptions
	ids   menuIDs
}

func pngBytes(img image.Image) []byte {
	if img == nil {
		return nil
	}
	var b bytes.Buffer
	png.Encode(&b, scaled(img, 36)) // 18 points at 2x
	return b.Bytes()
}

func (t *darwinTray) set(img image.Image, tooltip *string, items []MenuItem, menu bool) {
	var p unsafe.Pointer
	data := pngBytes(img)
	if len(data) > 0 {
		p = C.CBytes(data)
		defer C.free(p)
	}
	var tip *C.char
	if tooltip != nil {
		tip = C.CString(*tooltip)
		defer C.free(unsafe.Pointer(tip))
	}
	var js *C.char
	if menu {
		js = C.CString(menuJSON(items, &t.ids))
		defer C.free(unsafe.Pointer(js))
	}
	tmpl, has := 0, 0
	if t.opts.Template {
		tmpl = 1
	}
	if len(items) > 0 {
		has = 1
	}
	C.fishappTraySet(C.int(t.owner), p, C.int(len(data)), C.int(tmpl), tip, js, C.int(has))
}

func newTray(o TrayOptions) (trayImpl, error) {
	darwinMu.Lock()
	t := &darwinTray{owner: darwinNext, opts: o}
	darwinNext++
	darwinOwners[t.owner] = t
	darwinMu.Unlock()
	tip := o.Tooltip
	t.set(o.Icon, &tip, o.Menu, true)
	return t, nil
}

func (t *darwinTray) setMenu(items []MenuItem) error { t.set(nil, nil, items, true); return nil }
func (t *darwinTray) setIcon(img image.Image) error  { t.set(img, nil, nil, false); return nil }
func (t *darwinTray) setTooltip(s string) error      { t.set(nil, &s, nil, false); return nil }
func (t *darwinTray) notify(title, body string) error {
	return notify(t.opts.Title, title, body)
}

func (t *darwinTray) close() error {
	C.fishappTrayClose(C.int(t.owner))
	darwinMu.Lock()
	delete(darwinOwners, t.owner)
	darwinMu.Unlock()
	return nil
}

func setMenuBar(appName string, menus []MenuItem) error {
	name := C.CString(appName)
	defer C.free(unsafe.Pointer(name))
	js := C.CString(menuJSON(menus, &menuBarIDs))
	defer C.free(unsafe.Pointer(js))
	C.fishappSetMainMenu(name, js)
	return nil
}
