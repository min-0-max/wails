//go:build windows

package edge

import (
	"runtime"
	"testing"
	"unsafe"
	"weak"

	"github.com/wailsapp/wails/v3/internal/osmem"
)

// comAddr is a handler address as native code holds it: an integer that does
// not keep the Go object alive.
type comAddr uintptr

// Slots of the vtable of a handler: the three IUnknown methods, then Invoke.
const (
	addRefSlot  = 1
	releaseSlot = 2
	invokeSlot  = 3
)

// method returns the entry at slot of the handler's vtable. The first word of a
// handler is the address of its vtable, and both are read by copy, as native
// code reads them, so the address never becomes a Go pointer.
func (a comAddr) method(slot uintptr) ComProc {
	vtbl := osmem.Read[uintptr](uintptr(a))
	return osmem.Read[ComProc](vtbl + slot*unsafe.Sizeof(uintptr(0)))
}

func (a comAddr) addRef() uintptr {
	r, _, _ := a.method(addRefSlot).Call(uintptr(a))
	return r
}

func (a comAddr) release() uintptr {
	r, _, _ := a.method(releaseSlot).Call(uintptr(a))
	return r
}

// refCount returns the native references that handlerRefs records for the
// handler at the address.
func (a comAddr) refCount() uint32 {
	handlerRefs.Lock()
	defer handlerRefs.Unlock()
	for handler, count := range handlerRefs.counts {
		if uintptr(handler) == uintptr(a) {
			return count
		}
	}
	return 0
}

// collectGarbage runs several cycles with allocation churn so that freed
// handler memory is likely to be reused.
func collectGarbage() {
	for i := 0; i < 8; i++ {
		runtime.GC()
		churn := make([][]byte, 0, 256)
		for j := 0; j < cap(churn); j++ {
			churn = append(churn, make([]byte, 128))
		}
		runtime.KeepAlive(churn)
	}
}

func waitCollected[T any](p weak.Pointer[T]) bool {
	for i := 0; i < 10; i++ {
		collectGarbage()
		if p.Value() == nil {
			return true
		}
	}
	return false
}

// abandonWithNativeReference mirrors a timed-out initialization: native code
// takes a reference to the controller callback, then the window drops the
// Chromium. Only the handler address and a weak pointer escape.
//
//go:noinline
func abandonWithNativeReference(t *testing.T) (comAddr, weak.Pointer[Chromium]) {
	e := NewChromium()
	handler := comAddr(uintptr(unsafe.Pointer(e.controllerCompleted)))
	if refs := handler.addRef(); refs == 0 {
		t.Fatalf("AddRef returned %d", refs)
	}
	e.ShuttingDown()
	return handler, weak.Make(e)
}

func TestNativeReferenceKeepsAbandonedHandlerAlive(t *testing.T) {
	handler, instance := abandonWithNativeReference(t)
	collectGarbage()
	if instance.Value() == nil {
		// Invoking the handler now would read freed memory.
		t.Fatal("abandoned Chromium was collected while native code held its callback")
	}

	closed := false
	controller := &ICoreWebView2Controller{vtbl: &_ICoreWebView2ControllerVtbl{
		Close: NewComProc(func(uintptr) uintptr { closed = true; return 0 }),
	}}
	handler.method(invokeSlot).Call(uintptr(handler), 0, uintptr(unsafe.Pointer(controller)))
	if !closed {
		t.Fatal("late controller callback did not close the controller")
	}

	if refs := handler.release(); refs != 0 {
		t.Fatalf("final Release returned %d", refs)
	}
	if !waitCollected(instance) {
		t.Fatal("abandoned Chromium was retained after the final native Release")
	}
}
