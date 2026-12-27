//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

const (
	spiGetWorkArea = 0x0030
	defaultDPI     = 96
	// Keep a small gap between the window frame and the screen edges/taskbar.
	windowScreenMargin = 24
)

var (
	user32                    = syscall.NewLazyDLL("user32.dll")
	procSystemParametersInfoW = user32.NewProc("SystemParametersInfoW")
	procGetDpiForSystem       = user32.NewProc("GetDpiForSystem")
)

type winRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

// fitWindowSize clamps the desired window and minimum sizes to the available
// work area so the title bar (including the close button) always stays on
// screen. All values are in DIPs (96 DPI), matching Wails window sizing.
func fitWindowSize(preferredWidth, preferredHeight, minWidth, minHeight, workWidth, workHeight int) (width, height, fittedMinWidth, fittedMinHeight int) {
	width, height = preferredWidth, preferredHeight
	fittedMinWidth, fittedMinHeight = minWidth, minHeight
	if workWidth <= 0 || workHeight <= 0 {
		return
	}

	// Do not let a tiny work area collapse the margin below the minimum.
	marginX := windowScreenMargin
	if workWidth <= marginX*2 {
		marginX = 0
	}
	marginY := windowScreenMargin
	if workHeight <= marginY*2 {
		marginY = 0
	}
	availWidth := workWidth - marginX*2
	availHeight := workHeight - marginY*2

	width = min(width, availWidth)
	height = min(height, availHeight)
	fittedMinWidth = min(fittedMinWidth, width)
	fittedMinHeight = min(fittedMinHeight, height)
	if fittedMinWidth < 1 {
		fittedMinWidth = 1
	}
	if fittedMinHeight < 1 {
		fittedMinHeight = 1
	}
	return
}

// primaryWorkAreaDIPs returns the primary monitor's work area (excluding the
// taskbar) converted to DIPs.
func primaryWorkAreaDIPs() (width, height int, ok bool) {
	var r winRect
	if rv, _, _ := procSystemParametersInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&r)), 0); rv == 0 {
		return 0, 0, false
	}
	physicalWidth := int(r.Right - r.Left)
	physicalHeight := int(r.Bottom - r.Top)
	if physicalWidth <= 0 || physicalHeight <= 0 {
		return 0, 0, false
	}

	dpi := uintptr(defaultDPI)
	if procGetDpiForSystem.Find() == nil {
		if v, _, _ := procGetDpiForSystem.Call(); v != 0 {
			dpi = v
		}
	}
	width = physicalWidth * defaultDPI / int(dpi)
	height = physicalHeight * defaultDPI / int(dpi)
	if width <= 0 || height <= 0 {
		return 0, 0, false
	}
	return width, height, true
}

// initialWindowSize returns the startup window and minimum sizes, clamped to
// the primary monitor so the window never opens taller/wider than the screen.
func initialWindowSize(preferredWidth, preferredHeight, minWidth, minHeight int) (width, height, fittedMinWidth, fittedMinHeight int) {
	workWidth, workHeight, ok := primaryWorkAreaDIPs()
	if !ok {
		return preferredWidth, preferredHeight, minWidth, minHeight
	}
	return fitWindowSize(preferredWidth, preferredHeight, minWidth, minHeight, workWidth, workHeight)
}
