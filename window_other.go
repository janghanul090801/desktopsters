//go:build !windows

package main

// initialWindowSize returns the preferred window dimensions on platforms
// without a Windows work-area query. The window manager keeps the window
// usable on smaller displays.
func initialWindowSize(preferredWidth, preferredHeight, minWidth, minHeight int) (width, height, fittedMinWidth, fittedMinHeight int) {
	return preferredWidth, preferredHeight, minWidth, minHeight
}
