// SPDX-License-Identifier: Apache-2.0

package fishapp

import (
	"errors"
	"fmt"
	"image"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	pRegisterClassEx       = user32.NewProc("RegisterClassExW")
	pCreateWindowEx        = user32.NewProc("CreateWindowExW")
	pDefWindowProc         = user32.NewProc("DefWindowProcW")
	pDestroyWindow         = user32.NewProc("DestroyWindow")
	pGetMessage            = user32.NewProc("GetMessageW")
	pTranslateMessage      = user32.NewProc("TranslateMessage")
	pDispatchMessage       = user32.NewProc("DispatchMessageW")
	pPostMessage           = user32.NewProc("PostMessageW")
	pPostQuitMessage       = user32.NewProc("PostQuitMessage")
	pRegisterWindowMessage = user32.NewProc("RegisterWindowMessageW")
	pCreatePopupMenu       = user32.NewProc("CreatePopupMenu")
	pAppendMenu            = user32.NewProc("AppendMenuW")
	pDestroyMenu           = user32.NewProc("DestroyMenu")
	pTrackPopupMenu        = user32.NewProc("TrackPopupMenu")
	pSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	pGetCursorPos          = user32.NewProc("GetCursorPos")
	pCreateIconIndirect    = user32.NewProc("CreateIconIndirect")
	pDestroyIcon           = user32.NewProc("DestroyIcon")
	pGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	pShellNotifyIcon       = shell32.NewProc("Shell_NotifyIconW")
	pCreateDIBSection      = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap          = gdi32.NewProc("CreateBitmap")
	pDeleteObject          = gdi32.NewProc("DeleteObject")
	pGetModuleHandle       = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmNull        = 0x0000
	wmCommand     = 0x0111
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205
	wmContextMenu = 0x007B
	wmApp         = 0x8000
	wmTrayIcon    = wmApp + 1
	wmTrayUpdate  = wmApp + 2

	nimAdd        = 0
	nimModify     = 1
	nimDelete     = 2
	nimSetVersion = 4
	nifMessage    = 0x1
	nifIcon       = 0x2
	nifTip        = 0x4
	nifInfo       = 0x10
	nifShowTip    = 0x80
	niifInfo      = 0x1
	niifUser      = 0x4
	niifLargeIcon = 0x20

	mfString    = 0x0
	mfGrayed    = 0x1
	mfChecked   = 0x8
	mfPopup     = 0x10
	mfSeparator = 0x800

	tpmReturnCmd   = 0x100
	tpmRightButton = 0x2
	tpmBottomAlign = 0x20

	hwndMessage = ^uintptr(2) // (HWND)-3
	smCXSmIcon  = 49
)

type wndClassEx struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background windows.Handle
	MenuName, ClassName                *uint16
	IconSm                             windows.Handle
}

type msg struct {
	Hwnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
	Private uint32
}

// notifyIconData is NOTIFYICONDATAW, Windows Vista and later.
type notifyIconData struct {
	Size             uint32
	Wnd              windows.Handle
	ID               uint32
	Flags            uint32
	CallbackMessage  uint32
	Icon             windows.Handle
	Tip              [128]uint16
	State, StateMask uint32
	Info             [256]uint16
	TimeoutOrVersion uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	GUIDItem         windows.GUID
	BalloonIcon      windows.Handle
}

type iconInfo struct {
	IsIcon             int32
	XHotspot, YHotspot uint32
	Mask, Color        windows.Handle
}

type bitmapInfoHeader struct {
	Size                       uint32
	Width, Height              int32
	Planes, BitCount           uint16
	Compression, SizeImage     uint32
	XPelsPerMeter, YPelsPerMtr int32
	ClrUsed, ClrImportant      uint32
}

// winTray runs a message-only window on a locked OS thread; its
// methods post work to that thread.
type winTray struct {
	opts    TrayOptions
	hwnd    windows.Handle
	nid     notifyIconData
	icon    windows.Handle
	ids     menuIDs
	items   []MenuItem
	created uint32 // "TaskbarCreated": the taskbar restarted
	mu      sync.Mutex
	pending []func()
	done    chan struct{}
	closed  atomic.Bool
}

var (
	trays     sync.Map // hwnd -> *winTray
	classOnce sync.Once
	className = windows.StringToUTF16Ptr("FishAppTray")
	classErr  error
)

func wndProc(hwnd, m, wp, lp uintptr) uintptr {
	v, ok := trays.Load(windows.Handle(hwnd))
	if !ok {
		r, _, _ := pDefWindowProc.Call(hwnd, m, wp, lp)
		return r
	}
	t := v.(*winTray)
	switch uint32(m) {
	case wmTrayIcon:
		switch uint32(lp) & 0xffff {
		case wmLButtonUp:
			if t.opts.OnActivate != nil {
				go t.opts.OnActivate()
			} else {
				t.showMenu()
			}
		case wmRButtonUp, wmContextMenu:
			t.showMenu()
		}
		return 0
	case wmTrayUpdate:
		t.mu.Lock()
		work := t.pending
		t.pending = nil
		t.mu.Unlock()
		for _, f := range work {
			f()
		}
		return 0
	case wmClose:
		pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&t.nid)))
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		trays.Delete(windows.Handle(hwnd))
		pPostQuitMessage.Call(0)
		return 0
	}
	if t.created != 0 && uint32(m) == t.created {
		pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&t.nid)))
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wp, lp)
	return r
}

func newTray(o TrayOptions) (trayImpl, error) {
	t := &winTray{opts: o, items: o.Menu, done: make(chan struct{})}
	ready := make(chan error, 1)
	go t.loop(ready)
	if err := <-ready; err != nil {
		return nil, err
	}
	return t, nil
}

func (t *winTray) loop(ready chan<- error) {
	runtime.LockOSThread()
	defer close(t.done)
	classOnce.Do(func() {
		inst, _, _ := pGetModuleHandle.Call(0)
		wc := wndClassEx{WndProc: windows.NewCallback(wndProc), Instance: windows.Handle(inst), ClassName: className}
		wc.Size = uint32(unsafe.Sizeof(wc))
		if r, _, err := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			classErr = fmt.Errorf("fishapp: RegisterClassEx: %v", err)
		}
	})
	if classErr != nil {
		ready <- classErr
		return
	}
	hwnd, _, err := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, hwndMessage, 0, 0, 0)
	if hwnd == 0 {
		ready <- fmt.Errorf("fishapp: CreateWindowEx: %v", err)
		return
	}
	t.hwnd = windows.Handle(hwnd)
	trays.Store(t.hwnd, t)
	tc, _, _ := pRegisterWindowMessage.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("TaskbarCreated"))))
	t.created = uint32(tc)
	t.nid.Size = uint32(unsafe.Sizeof(t.nid))
	t.nid.Wnd = t.hwnd
	t.nid.ID = 1
	t.nid.Flags = nifMessage | nifTip | nifShowTip
	t.nid.CallbackMessage = wmTrayIcon
	copyUTF16(t.nid.Tip[:], t.opts.Tooltip)
	if t.opts.Icon != nil {
		if h, err := makeIcon(t.opts.Icon); err == nil {
			t.icon = h
			t.nid.Icon = h
			t.nid.Flags |= nifIcon
		}
	}
	if r, _, err := pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&t.nid))); r == 0 {
		trays.Delete(t.hwnd)
		pDestroyWindow.Call(hwnd)
		ready <- fmt.Errorf("fishapp: Shell_NotifyIcon: %v", err)
		return
	}
	t.nid.TimeoutOrVersion = 4 // NOTIFYICON_VERSION_4
	pShellNotifyIcon.Call(nimSetVersion, uintptr(unsafe.Pointer(&t.nid)))
	t.nid.TimeoutOrVersion = 0
	ready <- nil
	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	if t.icon != 0 {
		pDestroyIcon.Call(uintptr(t.icon))
	}
}

// do runs f on the tray's thread.
func (t *winTray) do(f func()) error {
	if t.closed.Load() {
		return errors.New("fishapp: the tray is closed")
	}
	t.mu.Lock()
	t.pending = append(t.pending, f)
	t.mu.Unlock()
	pPostMessage.Call(uintptr(t.hwnd), wmTrayUpdate, 0, 0)
	return nil
}

func (t *winTray) showMenu() {
	menu, _ := buildMenu(t.items, &t.ids)
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	var pt struct{ X, Y int32 }
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	// The menu closes when clicked elsewhere only if the window is in
	// front (Microsoft's documented workaround).
	pSetForegroundWindow.Call(uintptr(t.hwnd))
	id, _, _ := pTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightButton|tpmBottomAlign, uintptr(pt.X), uintptr(pt.Y), 0, uintptr(t.hwnd), 0)
	pPostMessage.Call(uintptr(t.hwnd), wmNull, 0, 0)
	if id != 0 {
		t.ids.clicked(int32(id))
	}
}

// buildMenu makes a Win32 popup menu. Items get the numbers menuIDs
// gives them, depth first, so TrackPopupMenu's result finds OnClick.
func buildMenu(items []MenuItem, ids *menuIDs) (uintptr, error) {
	ids.number(items, nil)
	next := int32(1)
	var fill func(menu uintptr, items []MenuItem)
	fill = func(menu uintptr, items []MenuItem) {
		for i := range items {
			it := &items[i]
			id := next
			next++
			var flags uintptr = mfString
			if it.Separator {
				flags = mfSeparator
			}
			if it.Disabled {
				flags |= mfGrayed
			}
			if it.Checkable && it.Checked {
				flags |= mfChecked
			}
			label := uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(it.Label)))
			if len(it.Items) > 0 {
				sub, _, _ := pCreatePopupMenu.Call()
				fill(sub, it.Items)
				pAppendMenu.Call(menu, flags|mfPopup, sub, label)
				continue
			}
			pAppendMenu.Call(menu, flags, uintptr(id), label)
		}
	}
	root, _, _ := pCreatePopupMenu.Call()
	if root == 0 {
		return 0, errors.New("fishapp: CreatePopupMenu failed")
	}
	fill(root, items)
	return root, nil
}

// makeIcon turns img into an HICON at the small icon size.
func makeIcon(img image.Image) (windows.Handle, error) {
	size, _, _ := pGetSystemMetrics.Call(smCXSmIcon)
	if size == 0 {
		size = 16
	}
	n := scaled(img, int(size)*2) // sharp at 200 % scaling; Windows shrinks it
	s := n.Bounds().Dx()
	hdr := bitmapInfoHeader{Width: int32(s), Height: -int32(s), Planes: 1, BitCount: 32}
	hdr.Size = uint32(unsafe.Sizeof(hdr))
	var bits unsafe.Pointer
	color, _, err := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&hdr)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if color == 0 {
		return 0, fmt.Errorf("CreateDIBSection: %v", err)
	}
	defer pDeleteObject.Call(color)
	px := unsafe.Slice((*byte)(bits), 4*s*s)
	for i := 0; i < s*s; i++ {
		p := n.Pix[4*i : 4*i+4]
		px[4*i], px[4*i+1], px[4*i+2], px[4*i+3] = p[2], p[1], p[0], p[3] // BGRA
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(s), uintptr(s), 1, 1, 0)
	defer pDeleteObject.Call(mask)
	ii := iconInfo{IsIcon: 1, Mask: windows.Handle(mask), Color: windows.Handle(color)}
	h, _, err := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	if h == 0 {
		return 0, fmt.Errorf("CreateIconIndirect: %v", err)
	}
	return windows.Handle(h), nil
}

func copyUTF16(dst []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(dst) {
		u = append(u[:len(dst)-1], 0)
	}
	copy(dst, u)
}

func (t *winTray) setMenu(items []MenuItem) error {
	return t.do(func() { t.items = items })
}

func (t *winTray) setIcon(img image.Image) error {
	return t.do(func() {
		h, err := makeIcon(img)
		if err != nil {
			return
		}
		old := t.icon
		t.icon, t.nid.Icon = h, h
		t.nid.Flags |= nifIcon
		pShellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&t.nid)))
		if old != 0 {
			pDestroyIcon.Call(uintptr(old))
		}
	})
}

func (t *winTray) setTooltip(s string) error {
	return t.do(func() {
		t.nid.Tip = [128]uint16{}
		copyUTF16(t.nid.Tip[:], s)
		pShellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&t.nid)))
	})
}

// notify shows a balloon, which Windows 10 and 11 show as a toast.
func (t *winTray) notify(title, body string) error {
	errc := make(chan error, 1)
	if err := t.do(func() {
		n := t.nid
		n.Flags = nifInfo
		copyUTF16(n.InfoTitle[:], title)
		copyUTF16(n.Info[:], body)
		n.InfoFlags = niifInfo
		if t.icon != 0 {
			n.InfoFlags = niifUser | niifLargeIcon
			n.BalloonIcon = t.icon
		}
		if r, _, err := pShellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&n))); r == 0 {
			errc <- fmt.Errorf("fishapp: notification: %v", err)
			return
		}
		errc <- nil
	}); err != nil {
		return err
	}
	select {
	case err := <-errc:
		return err
	case <-time.After(5 * time.Second):
		return errors.New("fishapp: the tray thread didn't answer")
	}
}

func (t *winTray) close() error {
	if t.closed.Swap(true) {
		return nil
	}
	pPostMessage.Call(uintptr(t.hwnd), wmClose, 0, 0)
	<-t.done
	return nil
}

// notify without a tray: an icon for the moment the toast needs.
func notify(appName, title, body string) error {
	t, err := newTray(TrayOptions{Title: appName, Tooltip: appName})
	if err != nil {
		return err
	}
	if err := t.notify(title, body); err != nil {
		t.close()
		return err
	}
	// Removing the icon at once would remove the toast too.
	go func() {
		time.Sleep(10 * time.Second)
		t.close()
	}()
	return nil
}
