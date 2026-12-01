//go:build windows

package hover

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	advKey    = `Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	valueName = "EnableSnapAssistFlyout"

	mouseKey             = `Control Panel\Mouse`
	spiSetMouseHoverTime = 0x0067
	spifUpdateIniFile    = 0x0001
	spifSendChange       = 0x0002

	hwndBroadcast   = 0xFFFF
	wmSettingChange = 0x001A
	smtoAbortIfHung = 0x0002
)

var (
	user32                    = windows.NewLazySystemDLL("user32.dll")
	procSendMessageTimeoutW   = user32.NewProc("SendMessageTimeoutW")
	procSystemParametersInfoW = user32.NewProc("SystemParametersInfoW")
)

// FlyoutDisabled returns true when the Windows 11 Snap Layouts hover grid is disabled (0).
func FlyoutDisabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, advKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()

	val, _, err := key.GetIntegerValue(valueName)
	if err != nil {
		return false
	}
	return val == 0
}

// SetFlyoutDisabled sets EnableSnapAssistFlyout to 0 (disabled) or 1 (enabled).
// Takes full effect after Windows Explorer restarts or on the next sign-in/reboot.
func SetFlyoutDisabled(disable bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, advKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open Advanced key: %w", err)
	}
	defer key.Close()

	var v uint32 = 1
	if disable {
		v = 0
	}
	if err := key.SetDWordValue(valueName, v); err != nil {
		return fmt.Errorf("write %s: %w", valueName, err)
	}

	area, _ := syscall.UTF16PtrFromString("TraySettings")
	var result uintptr
	procSendMessageTimeoutW.Call(
		hwndBroadcast,
		wmSettingChange,
		0,
		uintptr(unsafe.Pointer(area)),
		smtoAbortIfHung,
		500,
		uintptr(unsafe.Pointer(&result)),
	)
	return nil
}

// ResetMouseHoverTime restores the standard 400 ms Windows hover timing.
func ResetMouseHoverTime() {
	procSystemParametersInfoW.Call(
		spiSetMouseHoverTime,
		400,
		0,
		spifUpdateIniFile|spifSendChange,
	)
	if key, _, err := registry.CreateKey(registry.CURRENT_USER, mouseKey, registry.SET_VALUE); err == nil {
		_ = key.SetStringValue("MouseHoverTime", "400")
		key.Close()
	}
}