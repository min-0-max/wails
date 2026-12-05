//go:build linux && !android && (cgo || purego)

package webview

import (
	"testing"
)

// TestWebkitRequestBodyZeroLengthRead guards the io.Reader contract fix from
// #5668: a zero-length read must return (0, nil) and must not dereference &p[0]
// or the stream. The nil stream here would crash if the early return regressed,
// so no GTK runtime is needed.
func TestWebkitRequestBodyZeroLengthRead(t *testing.T) {
	b := &webkitRequestBody{}
	for _, p := range [][]byte{nil, {}, make([]byte, 0)} {
		n, err := b.Read(p)
		if n != 0 || err != nil {
			t.Fatalf("Read(len=%d) = (%d, %v), want (0, nil)", len(p), n, err)
		}
	}
}
