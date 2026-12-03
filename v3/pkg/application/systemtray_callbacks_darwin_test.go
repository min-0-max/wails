//go:build darwin && !ios && !server && !purego

package application

import "testing"

// The cgo backend enters Go through goSystrayMenuDisplayedCallback, which the
// main-thread worker calls for the menu delegate of the tray.
func TestSystrayMenuDisplayedCallback(t *testing.T) {
	first, second := NewMenu(), NewMenu()
	tray := &macosSystemTray{id: 4719, menu: first}
	systemTrayMap[tray.id] = tray
	defer delete(systemTrayMap, tray.id)

	goSystrayMenuDisplayedCallback(4719, 1)
	if !first.displayed.Load() {
		t.Fatal("open did not mark the tray menu displayed")
	}

	// SetMenu while open: the close must clear the menu that was shown.
	tray.menu = second
	goSystrayMenuDisplayedCallback(4719, 0)
	if first.displayed.Load() || second.displayed.Load() {
		t.Fatal("close left a menu marked displayed")
	}
}
