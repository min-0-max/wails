//go:build darwin && !ios && !server && !purego

package mainthreadharness

/*
#cgo CFLAGS: -mmacosx-version-min=12.0 -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework UniformTypeIdentifiers

#import <Cocoa/Cocoa.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#include <pthread.h>
#include <stdlib.h>
#include <string.h>

// Defined in package application.
extern void wailsSetOpenPanelFilter(NSOpenPanel *panel, NSArray<NSString *> *extensions);

// Runs call on the main thread, where AppKit wants its panels, and returns once it ran. The test binary turns the
// main run loop, so the main queue is drained.
static void wailsOpenPanelOnMain(void (^call)(void)) {
	if (pthread_main_np()) {
		call();
	} else {
		dispatch_sync(dispatch_get_main_queue(), call);
	}
}

static NSArray<NSString *> *wailsStrings(char **values, int count) {
	NSMutableArray<NSString *> *strings = [NSMutableArray arrayWithCapacity:count];
	for (int i = 0; i < count; i++) {
		[strings addObject:[NSString stringWithUTF8String:values[i]]];
	}
	return strings;
}

// Filters a panel that is never shown by the extensions, and writes the
// identifiers of the content types the panel allows, one per line, whether
// the panel holds a file type restriction, and, for each path, whether the
// panel's delegate enables it.
static char *wailsProbeOpenPanelFilter(char **extensions, int extensionCount, char **paths, int pathCount, int *restricted, int *enabled) {
	__block char *types = NULL;
	wailsOpenPanelOnMain(^{
		NSOpenPanel *panel = [NSOpenPanel openPanel];
		wailsSetOpenPanelFilter(panel, wailsStrings(extensions, extensionCount));

		NSMutableArray<NSString *> *identifiers = [NSMutableArray array];
		for (UTType *type in panel.allowedContentTypes) {
			[identifiers addObject:type.identifier];
		}
		types = strdup([[identifiers componentsJoinedByString:@"\n"] UTF8String]);

		// allowedFileTypes is the only public view of a restriction made with
		// file types that have no content type. A new panel reports no
		// content types and nil file types. After setAllowedFileTypes: with
		// tar.gz it reports no content types and an empty list of file types,
		// so allowedContentTypes cannot tell the two apart, and the delegate
		// decides on file names alone, whatever the panel restricts. nil is
		// the only value that allows every file.
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wdeprecated-declarations"
		*restricted = panel.allowedFileTypes != nil;
#pragma clang diagnostic pop

		id<NSOpenSavePanelDelegate> delegate = panel.delegate;
		for (int i = 0; i < pathCount; i++) {
			NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:paths[i]]];
			enabled[i] = [delegate panel:panel shouldEnableURL:url];
		}
		[panel setDelegate:nil];
		[(id)delegate release];
	});
	return types;
}
*/
import "C"

import (
	"strings"
	"unsafe"
)

// OpenPanelFilter is what an open dialog's panel does with a file filter.
type OpenPanelFilter struct {
	// ContentTypes holds the identifiers of the content types the panel allows.
	ContentTypes []string
	// Restricted reports whether the panel limits its files to file types.
	Restricted bool
	// Enabled reports, for each path, whether the panel's delegate enables it.
	Enabled []bool
}

// ProbeOpenPanelFilter applies the file filter of an open dialog, built from
// the extensions, to a panel that is never shown, and reads it back.
func ProbeOpenPanelFilter(extensions, paths []string) OpenPanelFilter {
	cExtensions := cStrings(extensions)
	defer freeCStrings(cExtensions)
	cPaths := cStrings(paths)
	defer freeCStrings(cPaths)

	var restricted C.int
	enabled := make([]C.int, len(paths)+1)
	types := C.wailsProbeOpenPanelFilter(first(cExtensions), C.int(len(extensions)), first(cPaths), C.int(len(paths)), &restricted, &enabled[0])
	defer C.free(unsafe.Pointer(types))

	filter := OpenPanelFilter{Restricted: restricted != 0}
	if s := C.GoString(types); s != "" {
		filter.ContentTypes = strings.Split(s, "\n")
	}
	for _, e := range enabled[:len(paths)] {
		filter.Enabled = append(filter.Enabled, e != 0)
	}
	return filter
}

func cStrings(values []string) []*C.char {
	result := make([]*C.char, len(values))
	for i, v := range values {
		result[i] = C.CString(v)
	}
	return result
}

func freeCStrings(values []*C.char) {
	for _, v := range values {
		C.free(unsafe.Pointer(v))
	}
}

func first(values []*C.char) **C.char {
	if len(values) == 0 {
		return nil
	}
	return &values[0]
}
