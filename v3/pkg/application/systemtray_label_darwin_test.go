//go:build darwin && !ios && !server && !purego

package application

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application/internal/mainthreadharness"
)

// A label with colours reaches the status item's button with its colours.
func TestSystemTrayANSILabelReachesTheButton(t *testing.T) {
	if !appKitReady {
		t.Fatal("AppKit is not available")
	}
	title, sameAttributes := mainthreadharness.StatusItemLabel("CPU 42%")
	if title != "CPU 42%" || !sameAttributes {
		t.Errorf("the button shows %q with the label's attributes = %v, want %q with them", title, sameAttributes, "CPU 42%")
	}
}
