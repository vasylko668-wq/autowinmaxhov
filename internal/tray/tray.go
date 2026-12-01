//go:build windows

package tray

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"winmax/internal/autostart"
	"winmax/internal/daemon"
	"winmax/internal/hover"
)

const (
	wmDestroy   = 0x0002
	wmCommand   = 0x0111
	wmRButtonUp = 0x0205
	wmLButtonUp = 0x0202
	wmUserTray  = 0x0400 + 1

	nimAdd    = 0x00000000
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString    = 0x00000000
	mfSeparator = 0x00000800
	mfChecked   = 0x00000008
	mfUnchecked = 0x00000000

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020

	idiApplication = 32512

	idToggleFullScreen = 1001
	idToggleHover      = 1002
	idToggleAutostart  = 1003
	idExit             = 1004
)

type point struct {
	X, Y int32
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procLoadIconW           = user32.NewProc("LoadIconW")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procAppendMenuW         = user32.NewProc("AppendMenuW")
	procTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procShellNotifyIconW    = shell32.NewProc("Shell_NotifyIconW")
)

type Controller struct {
	daemon *daemon.Daemon
	hwnd   uintptr
}

var globalCtrl *Controller

func Setup(d *daemon.Daemon) (*Controller, error) {
	c := &Controller{daemon: d}
	globalCtrl = c

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("AutoWinMaxHovTrayClass")
	hIcon, _, _ := procLoadIconW.Call(hInst, 1)

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(trayWndProc),
		HInstance:     hInst,
		HIcon:         hIcon,
		LpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(className)),
		0, 0, 0, 0, 0, 0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return nil, fmt.Errorf("create tray window: %w", err)
	}
	c.hwnd = hwnd

	nid := notifyIconDataW{
		CbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:             hwnd,
		UID:              1,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmUserTray,
		HIcon:            hIcon,
	}
	tip, _ := syscall.UTF16FromString("AutoWinMaxHov - Windows 11 Full Screen & Hover")
	copy(nid.SzTip[:], tip)

	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	return c, nil
}

func (c *Controller) Close() {
	if c == nil || c.hwnd == 0 {
		return
	}
	nid := notifyIconDataW{
		CbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:   c.hwnd,
		UID:    1,
	}
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	procDestroyWindow.Call(c.hwnd)
	c.hwnd = 0
}

func trayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmUserTray:
		if lParam == wmRButtonUp || lParam == wmLButtonUp {
			if globalCtrl != nil {
				globalCtrl.showMenu()
			}
		}
		return 0
	case wmCommand:
		if globalCtrl != nil {
			globalCtrl.handleCommand(uint16(wParam & 0xFFFF))
		}
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func (c *Controller) showMenu() {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	fullScreenOn := c.daemon.IsEnabled()
	hoverDisabled := hover.FlyoutDisabled()
	_, autostartOn, _ := autostart.Enabled()

	appendCheckItem(hMenu, idToggleFullScreen, "Auto Full Screen", fullScreenOn)
	appendCheckItem(hMenu, idToggleHover, "Disable Hover Grid", hoverDisabled)
	appendCheckItem(hMenu, idToggleAutostart, "Autostart", autostartOn)
	procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)

	exitText, _ := syscall.UTF16PtrFromString("Exit")
	procAppendMenuW.Call(hMenu, mfString, idExit, uintptr(unsafe.Pointer(exitText)))

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(c.hwnd)
	procTrackPopupMenu.Call(hMenu, tpmRightButton|tpmBottomAlign, uintptr(pt.X), uintptr(pt.Y), 0, c.hwnd, 0)
}

func appendCheckItem(hMenu uintptr, id uintptr, label string, checked bool) {
	flags := uintptr(mfString | mfUnchecked)
	if checked {
		flags = uintptr(mfString | mfChecked)
	}
	text, _ := syscall.UTF16PtrFromString(label)
	procAppendMenuW.Call(hMenu, flags, id, uintptr(unsafe.Pointer(text)))
}

func (c *Controller) handleCommand(id uint16) {
	switch id {
	case idToggleFullScreen:
		c.daemon.SetEnabled(!c.daemon.IsEnabled())
	case idToggleHover:
		hover.ResetMouseHoverTime()
		_ = hover.SetFlyoutDisabled(!hover.FlyoutDisabled())
	case idToggleAutostart:
		_, cur, _ := autostart.Enabled()
		if cur {
			_ = autostart.Uninstall()
		} else {
			if exe, err := os.Executable(); err == nil {
				if abs, err := filepath.Abs(exe); err == nil {
					_ = autostart.Install(abs)
				}
			}
		}
	case idExit:
		c.Close()
		procPostQuitMessage.Call(0)
	}
}