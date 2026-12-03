//go:build darwin && purego && !ios && !server

package application

import "testing"

// openPanelContentTypes filters a panel that is never shown by the extensions and returns the identifiers of the
// content types the panel allows.
func openPanelContentTypes(extensions []string) []string {
	var identifiers []string
	runOnMain(func() {
		panel := class("NSOpenPanel").send("openPanel")
		delegate := setOpenPanelFilter(panel, extensions)
		types := panel.send("allowedContentTypes")
		for i := 0; i < get[int](types, "count"); i++ {
			identifiers = append(identifiers, types.send("objectAtIndex:", i).send("identifier").string())
		}
		panel.send("setDelegate:", id(0))
		releaseOpenPanelDelegate(delegate)
	})
	return identifiers
}

// A filter whose extensions all have content types limits the panel to those content types.
func TestOpenPanelFilterWithContentTypes(t *testing.T) {
	got := openPanelContentTypes([]string{"png", "jpg"})
	if len(got) != 2 || got[0] != "public.png" || got[1] != "public.jpeg" {
		t.Errorf("the panel allows the content types %q, want public.png and public.jpeg", got)
	}
}

// A filter with an extension that has no content type, such as tar.gz, leaves the panel without a type restriction,
// so the delegate filters by the suffix and the archives stay visible.
func TestOpenPanelFilterWithAnExtensionWithoutContentType(t *testing.T) {
	if got := openPanelContentTypes([]string{"tar.gz", "png"}); len(got) != 0 {
		t.Errorf("the panel allows the content types %q, want no restriction", got)
	}
}
