package devmgr

import (
	"errors"
	"syscall"
)

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	procEnumWindows = user32.NewProc("EnumWindows")
	procShowWindow  = user32.NewProc("ShowWindow")
	procIsWindow    = user32.NewProc("IsWindowVisible")
)

const (
	SW_MINIMIZE = 6
)

func minimizeAllWindows() error {
	// Callback function to enumerate all windows
	cb := syscall.NewCallback(func(h syscall.Handle, _ uintptr) uintptr {
		// Check if the window is visible
		isVisible, _, _ := procIsWindow.Call(uintptr(h))
		if isVisible != 0 {
			// Try to minimize the window
			ret, _, _ := procShowWindow.Call(uintptr(h), SW_MINIMIZE)
			if ret == 0 {
				// ShowWindow failed
				return 0 // Stop enumeration and return failure
			}
		}
		return 1 // Continue enumeration
	})

	// Call EnumWindows and check if it succeeds
	ret, _, err := procEnumWindows.Call(cb, 0)
	if ret == 0 {
		// EnumWindows failed
		return errors.New("failed to enumerate windows: " + err.Error())
	}

	return nil
}