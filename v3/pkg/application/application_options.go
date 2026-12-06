package application

import (
	"io/fs"
	"log/slog"
	"net/http"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/internal/assetserver"
)

// Options contains the options for the application
type Options struct {
	// Name is the name of the application (used in the default about box)
	Name string

	// Description is the description of the application (used in the default about box)
	Description string

	// Icon is the icon of the application (used in the default about box)
	Icon []byte

	// Mac is the Mac specific configuration for Mac builds
	Mac MacOptions

	// Windows is the Windows specific configuration for Windows builds
	Windows WindowsOptions

	// Linux is the Linux specific configuration for Linux builds
	Linux LinuxOptions

	// IOS is the iOS specific configuration for iOS builds
	IOS IOSOptions

	// Android is the Android specific configuration for Android builds
	Android AndroidOptions

	// Services allows you to bind Go methods to the frontend.
	Services []Service

	// MarshalError will be called if non-nil
	// to marshal to JSON the error values returned by service methods.
	//
	// MarshalError is not allowed to fail,
	// but it may return a nil slice to fall back
	// to the default error handling mechanism.
	//
	// If the returned slice is not nil, it must contain valid JSON.
	MarshalError func(error) []byte

	// BindAliases allows you to specify alias IDs for your bound methods.
	// Example: `BindAliases: map[uint32]uint32{1: 1411160069}` states that alias ID 1 maps to the Go method with ID 1411160069.
	BindAliases map[uint32]uint32

	// Logger is a slog.Logger instance used for logging Wails system messages (not application messages).
	// If not defined, a default logger is used.
	Logger *slog.Logger

	// LogLevel defines the log level of the Wails system logger.
	LogLevel slog.Level

	// Assets are the application assets to be used.
	Assets AssetOptions

	// Flags are key value pairs that are available to the frontend.
	// This is also used by Wails to provide information to the frontend.
	Flags map[string]any

	// PanicHandler is called when a panic occurs
	PanicHandler func(*PanicDetails)

	// DisableDefaultSignalHandler disables the default signal handler
	DisableDefaultSignalHandler bool

	// KeyBindings is a map of key bindings to functions
	KeyBindings map[string]func(window Window)

	// OnShutdown is called when the application is about to terminate.
	// This is useful for cleanup tasks.
	// The shutdown process blocks until this function returns.
	OnShutdown func()

	// PostShutdown is called after the application
	// has finished shutting down, just before process termination.
	// This is useful for testing and logging purposes
	// on platforms where the Run() method does not return.
	// When PostShutdown is called, the application instance is not usable anymore.
	// The shutdown process blocks until this function returns.
	PostShutdown func()

	// ShouldQuit is a function that is called when the user tries to quit the application.
	// If the function returns true, the application will quit.
	// If the function returns false, the application will not quit.
	ShouldQuit func() bool

	// RawMessageHandler is called when the frontend sends a raw message.
	// This is useful for implementing custom frontend-to-backend communication.
	RawMessageHandler func(window Window, message string, originInfo *OriginInfo)

	// WarningHandler is called when a warning occurs
	WarningHandler func(string)

	// ErrorHandler is called when an error occurs
	ErrorHandler func(err error)

	// File extensions associated with the application
	// Example: [".txt", ".md"]
	// The '.' is required
	FileAssociations []string

	// SingleInstance options for single instance functionality
	SingleInstance *SingleInstanceOptions

	// Transport allows you to provide a custom IPC transport layer.
	// When set, Wails will use your transport instead of the default HTTP fetch-based transport.
	// This allows you to use WebSockets, custom protocols, or any other transport mechanism
	// while retaining all Wails generated bindings and event communication.
	//
	// The default transport uses HTTP fetch requests to /wails/runtime + events via js.Exec in webview.
	// If not specified, the default transport is used.
	//
	// Example use case: Implementing WebSocket-based or PostMessage IPC.
	Transport Transport

	// Server configures the HTTP server for server mode.
	// Server mode is enabled by building with the "server" build tag:
	//   go build -tags server
	//
	// In server mode, the application runs as an HTTP server without a native window.
	// This enables deploying the same Wails application as a web server for:
	//   - Docker/container deployments
	//   - Server-side rendering
	//   - Web-only access without desktop dependencies
	Server ServerOptions
}

// ServerOptions configures the HTTP server for headless mode.
type ServerOptions struct {
	// Host is the address to bind to.
	// Default: "localhost" for security. Use "0.0.0.0" for all interfaces.
	Host string

	// Port is the port to listen on.
	// Default: 8080
	Port int

	// ReadTimeout is the maximum duration for reading the entire request.
	// Default: 30 seconds
	ReadTimeout time.Duration

	// WriteTimeout is the maximum duration before timing out writes of the response.
	// Default: 30 seconds
	WriteTimeout time.Duration

	// IdleTimeout is the maximum duration to wait for the next request.
	// Default: 120 seconds
	IdleTimeout time.Duration

	// ShutdownTimeout is the maximum duration to wait for active connections to close.
	// Default: 30 seconds
	ShutdownTimeout time.Duration

	// WebSocketOriginPatterns lists additional origins permitted to connect to
	// the server's WebSocket endpoints and to call /wails/runtime. The request
	// host is always permitted, so the default empty list enforces same-origin
	// requests. It is intended for reverse-proxy deployments where the public
	// origin differs from the Host seen by the application; add the public
	// origin here when a proxy rewrites the Host header. Frontends served from
	// a different origin calling /wails/runtime directly are not supported:
	// the endpoint emits no CORS headers and rejects preflight requests.
	// Patterns follow path.Match syntax; include a scheme to match both scheme
	// and host.
	//
	// When the server binds a loopback address (the default "localhost",
	// 127.0.0.0/8 or ::1), requests are also rejected with HTTP 403 unless
	// their Host header is localhost, an IP literal, the bind host, or matches
	// the host part of one of these patterns. This blocks DNS rebinding,
	// where a hostile page repoints its own name at 127.0.0.1.
	WebSocketOriginPatterns []string

	// WebSocketAllowAllOrigins disables origin verification for the server's
	// WebSocket endpoints and /wails/runtime. This is unsafe for servers
	// reachable by untrusted browser content and should be enabled only when
	// an application deliberately accepts that CSRF risk. It does not disable
	// the loopback Host check; trust additional hostnames through
	// WebSocketOriginPatterns.
	WebSocketAllowAllOrigins bool

	// TLS configures HTTPS. If nil, HTTP is used.
	TLS *TLSOptions
}

// TLSOptions configures HTTPS for the headless server.
type TLSOptions struct {
	// CertFile is the path to the TLS certificate file.
	CertFile string

	// KeyFile is the path to the TLS private key file.
	KeyFile string
}

// AssetOptions defines the configuration of the AssetServer.
type AssetOptions struct {
	// Handler which serves all the content to the WebView.
	Handler http.Handler

	// Middleware is a HTTP Middleware which allows to hook into the AssetServer request chain. It allows to skip the default
	// request handler dynamically, e.g. implement specialized Routing etc.
	// The Middleware is called to build a new `http.Handler` used by the AssetSever and it also receives the default
	// handler used by the AssetServer as an argument.
	//
	// This middleware injects itself before any of Wails internal middlewares.
	//
	// If not defined, the default AssetServer request chain is executed.
	//
	// Multiple Middlewares can be chained together with:
	//   ChainMiddleware(middleware ...Middleware) Middleware
	Middleware Middleware

	// DisableLogging disables logging of the AssetServer. By default, the AssetServer logs every request.
	DisableLogging bool
}

// Middleware defines HTTP middleware that can be applied to the AssetServer.
// The handler passed as next is the next handler in the chain. One can decide to call the next handler
// or implement a specialized handling.
type Middleware func(next http.Handler) http.Handler

// ChainMiddleware allows chaining multiple middlewares to one middleware.
func ChainMiddleware(middleware ...Middleware) Middleware {
	return func(h http.Handler) http.Handler {
		for i := len(middleware) - 1; i >= 0; i-- {
			h = middleware[i](h)
		}
		return h
	}
}

// AssetFileServerFS returns a http handler which serves the assets from the fs.FS.
// If an external devserver has been provided 'FRONTEND_DEVSERVER_URL' the files are being served
// from the external server, ignoring the `assets`.
func AssetFileServerFS(assets fs.FS) http.Handler {
	return assetserver.NewAssetFileServer(assets)
}

// BundledAssetFileServer returns a http handler which serves the assets from the fs.FS.
// If an external devserver has been provided 'FRONTEND_DEVSERVER_URL' the files are being served
// from the external server, ignoring the `assets`.
// It also serves the compiled runtime.js file at `/wails/runtime.js`.
// It will provide the production runtime.js file from the embedded assets if the `production` tag is used.
func BundledAssetFileServer(assets fs.FS) http.Handler {
	return assetserver.NewBundledAssetFileServer(assets)
}

/******** Mac Options ********/

// ActivationPolicy is the activation policy for the application.
type ActivationPolicy int

const (
	// ActivationPolicyRegular is used for applications that have a user interface,
	ActivationPolicyRegular ActivationPolicy = iota
	// ActivationPolicyAccessory is used for applications that do not have a main window,
	// such as system tray applications or background applications.
	ActivationPolicyAccessory
	ActivationPolicyProhibited
)

// MacOptions contains options for macOS applications.
type MacOptions struct {
	// ActivationPolicy is the activation policy for the application. Defaults to
	// applicationActivationPolicyRegular.
	ActivationPolicy ActivationPolicy
	// If set to true, the application will terminate when the last window is closed.
	ApplicationShouldTerminateAfterLastWindowClosed bool
	// DisableActivationOnLaunch stops a regular application from activating itself
	// when it finishes launching. macOS still activates an application that a person
	// opens, and an application launched in the background (for example with
	// `open -g`) stays behind the frontmost application.
	DisableActivationOnLaunch bool
	// WindowShow, when set, does what Show does to a standard window, in place of
	// making it key and ordering it front: the application decides where the window
	// goes. It receives the NSWindow. A panel and a notch window keep their own show.
	WindowShow func(window unsafe.Pointer)
}

/****** Windows Options *******/

// WindowsOptions contains options for Windows applications.
type WindowsOptions struct {

	// Window class name
	// Default: WailsWebviewWindow
	WndClass string

	// WndProcInterceptor is a function that will be called for every message sent in the application.
	// Use this to hook into the main message loop. This is useful for handling custom window messages.
	// If `shouldReturn` is `true` then `returnCode` will be returned by the main message loop.
	// If `shouldReturn` is `false` then returnCode will be ignored and the message will be processed by the main message loop.
	WndProcInterceptor func(hwnd uintptr, msg uint32, wParam, lParam uintptr) (returnCode uintptr, shouldReturn bool)

	// DisableQuitOnLastWindowClosed disables the auto quit of the application if the last window has been closed.
	DisableQuitOnLastWindowClosed bool

	// WindowShow, when set, does what Show does to a window, in place of
	// ShowWindow with SW_SHOW, which activates the window: the application
	// decides whether the window takes the foreground. It receives the HWND
	// on the UI thread. A modal window keeps its own show.
	WindowShow func(window uintptr)

	// WebviewReady, when set, receives the HWND of a window, the
	// ICoreWebView2 and the ICoreWebView2Controller of its WebView2 on the
	// UI thread each time the window has a new controller set up: once
	// after its creation, and after a rebuild that replaced a controller
	// whose browser process ended. The pointers stay valid until
	// WebviewClosed of the window; the receiver adds a reference to keep
	// them longer.
	WebviewReady func(window uintptr, webview, controller unsafe.Pointer)

	// WebviewClosed, when set, receives the HWND of a window on the UI
	// thread before the window closes the controller that WebviewReady
	// gave: as the window closes, and before a rebuild replaces the
	// controller.
	WebviewClosed func(window uintptr)

	// Path where the WebView2 stores the user data. If empty %APPDATA%\[BinaryName.exe] will be used.
	// If the path is not valid, a messagebox will be displayed with the error and the app will exit with error code.
	WebviewUserDataPath string

	// Path to the directory with WebView2 executables. If empty WebView2 installed in the system will be used.
	WebviewBrowserPath string

	// EnabledFeatures, DisabledFeatures and AdditionalBrowserArgs configure the WebView2 browser.
	// These apply globally to ALL windows because WebView2 shares a single browser environment.
	// See: https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/webview-features-flags
	// AdditionalBrowserArgs must include the "--" prefix, e.g. "--remote-debugging-port=9222"
	EnabledFeatures       []string
	DisabledFeatures      []string
	AdditionalBrowserArgs []string

	// UseVisualHosting forces WebView2 to use IDCompositionVisual hosting
	// instead of the default windowed (HWND-child) hosting. Set this to
	// true if your app is used over RDP — particularly the Microsoft
	// Remote Desktop iOS client, which provisions a Retina-optimised
	// virtual monitor mid-session whose DPI context differs from the
	// session's. With windowed hosting that DPI mismatch forces a
	// synchronous DComp re-marshal on every WebView2 controller call
	// (PutIsVisible, MoveFocus, first-paint, surface release), each
	// blocking the UI thread for ~2 seconds and persisting until the
	// server is rebooted. Visual hosting eliminates that re-marshal.
	//
	// Implementation: sets the COREWEBVIEW2_FORCED_HOSTING_MODE env var
	// to COREWEBVIEW2_HOSTING_MODE_WINDOW_TO_VISUAL before WebView2 is
	// initialised. Must be set before app.Run().
	//
	// See: https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/windowed-vs-visual-hosting
	// See: https://github.com/MicrosoftEdge/WebView2Feedback/issues/5248
	// See: https://github.com/MicrosoftEdge/WebView2Feedback/issues/4485
	UseVisualHosting bool
}

/********* Linux Options *********/

// LinuxOptions contains options for Linux applications.
type LinuxOptions struct {
	// DisableQuitOnLastWindowClosed disables the auto quit of the application if the last window has been closed.
	DisableQuitOnLastWindowClosed bool

	// ProgramName is used to set the program's name for the window manager via GTK's g_set_prgname().
	//This name should not be localized. [see the docs]
	//
	//When a .desktop file is created this value helps with window grouping and desktop icons when the .desktop file's Name
	//property differs form the executable's filename.
	//
	//Defaults to ApplicationID when that is set, because GTK takes the Wayland
	//surface app_id from the program name: leaving this empty there would have
	//windows fall back to the executable's name and stop matching the .desktop
	//file. Applications that set neither option keep the executable's name.
	//
	//[see the docs]: https://docs.gtk.org/glib/func.set_prgname.html
	ProgramName string

	// ApplicationID overrides the GTK application id, which otherwise defaults
	// to "org.wails." followed by a sanitised Name.
	//
	// The id has to satisfy g_application_id_is_valid(): two or more non-empty
	// elements separated by a '.', each holding only the ASCII characters A-Z,
	// a-z, 0-9, '_' and '-', none of them starting with a digit, and at most
	// 255 characters in total, e.g. "com.example.MyApp". An id that does not is
	// reported through the error handler and replaced with the derived default,
	// because GTK only asserts on it and would abort the process instead.
	//
	// Sandboxed builds have to set this. A flatpak may only own bus names
	// prefixed with its app id, and WebKit asks the portal to own
	// "<application id>.Sandboxed.WebProcess-<uuid>" for the accessibility bus.
	// With the default id that request is refused and the web process aborts,
	// taking the application down from inside g_application_run.
	//
	// See: https://docs.gtk.org/gio/type_func.Application.id_is_valid.html
	ApplicationID string

	// RunLoop is the address of a C function
	//
	//	int run(int (*loop)(GApplication *, int, char **), GApplication *application,
	//	        int argc, char **argv, void (*ended)(int status))
	//
	// that runs the GTK main loop of the purego GTK3 build on linux/amd64 and
	// linux/arm64. Run calls it on the main thread in place of
	// g_application_run, with g_application_run as loop. It calls loop, then
	// calls ended with the status of loop and keeps the main thread in C until
	// the process ends; it does not return. ended starts the end of the
	// application on a goroutine, which releases the application, shuts the
	// services down and ends the process with the status, so Run does not
	// return.
	//
	// RunLoop and WorkerQuery are set together, and the application installs
	// them with the handoffs of the purego replacement (purego.SetHandoff), so
	// that a callback that GTK enters on the main thread runs on a worker
	// thread and a toolkit call of Go runs on the main thread. With neither,
	// Run calls g_application_run on the main thread. Other builds refuse them.
	RunLoop uintptr

	// WorkerQuery is the address of a C function bool is_worker(void) that
	// reports whether the calling thread is the worker thread that runs the Go
	// code of the callbacks of the main thread. isOnMainThread counts that
	// thread as the main thread of Wails, so InvokeSync and InvokeAsync run
	// their function inline on it. See RunLoop.
	WorkerQuery uintptr
}

/********* iOS Options *********/

// IOSOptions contains options for iOS applications.
type IOSOptions struct {
	// DisableInputAccessoryView controls whether the iOS WKWebView shows the
	// input accessory toolbar (the bar with Next/Previous/Done) above the keyboard.
	// Default: false (accessory bar is shown).
	// true  => accessory view is disabled/hidden
	// false => accessory view is enabled/shown
	DisableInputAccessoryView bool

	// Scrolling & Bounce (defaults: scroll/bounce/indicators are enabled on iOS)
	// Use Disable* to keep default true behavior without surprising zero-values.
	DisableScroll           bool
	DisableBounce           bool
	DisableScrollIndicators bool

	// Navigation gestures (default false)
	EnableBackForwardNavigationGestures bool

	// Link previews (default true on iOS)
	// Use Disable* so default (false) means previews are enabled.
	DisableLinkPreview bool

	// Media playback
	// Inline playback (default false) -> Enable*
	EnableInlineMediaPlayback bool
	// Autoplay without user action (default false) -> Enable*
	EnableAutoplayWithoutUserAction bool

	// Inspector / Debug (default true in dev)
	// Use Disable* so default (false) keeps inspector enabled.
	DisableInspectable bool

	// User agent customization
	// If empty, defaults apply. ApplicationNameForUserAgent defaults to "wails.io".
	UserAgent                   string
	ApplicationNameForUserAgent string

	// BackgroundColour is the app-wide background colour for the main iOS window,
	// shown before the WebView paints. Set it to match your web background to
	// avoid a white flash on launch. Defaults to white when left at its zero
	// value.
	BackgroundColour RGBA

	// EnableNativeTabs enables a native iOS UITabBar at the bottom of the screen.
	// When enabled, the native tab bar will dispatch a 'nativeTabSelected' CustomEvent
	// to the window with detail: { index: number }.
	// NOTE: If NativeTabsItems has one or more entries, native tabs are auto-enabled
	// regardless of this flag, and the provided items will be used.
	EnableNativeTabs bool

	// NativeTabsItems configures the labels and optional SF Symbol icons for the
	// native UITabBar. If one or more items are provided, native tabs are automatically
	// enabled. If empty and EnableNativeTabs is true, default items are used.
	NativeTabsItems []NativeTabItem
}

// NativeTabItem describes a single item in the iOS native UITabBar.
// SystemImage is the SF Symbols name to use for the icon (iOS 13+). If empty or
// unavailable on the current OS, no icon is shown.
type NativeTabItem struct {
	Title       string        `json:"Title"`
	SystemImage NativeTabIcon `json:"SystemImage"`
}

// NativeTabIcon is a string-based enum for SF Symbols.
// It allows using predefined constants for common symbols while still accepting
// any valid SF Symbols name as a plain string.
//
// Example:
//
//	NativeTabsItems: []NativeTabItem{
//	  { Title: "Home", SystemImage: NativeTabIconHouse },
//	  { Title: "Settings", SystemImage: "gearshape" }, // arbitrary string still allowed
//	}
type NativeTabIcon string

const (
	// Common icons
	NativeTabIconNone    NativeTabIcon = ""
	NativeTabIconHouse   NativeTabIcon = "house"
	NativeTabIconGear    NativeTabIcon = "gear"
	NativeTabIconStar    NativeTabIcon = "star"
	NativeTabIconPerson  NativeTabIcon = "person"
	NativeTabIconBell    NativeTabIcon = "bell"
	NativeTabIconMagnify NativeTabIcon = "magnifyingglass"
	NativeTabIconList    NativeTabIcon = "list.bullet"
	NativeTabIconFolder  NativeTabIcon = "folder"
)

/********* Android Options *********/

// AndroidOptions contains options for Android applications.
type AndroidOptions struct {
	// DisableScroll disables scrolling in the WebView
	DisableScroll bool

	// DisableBounce disables the overscroll bounce effect
	DisableOverscroll bool

	// EnableZoom allows pinch-to-zoom in the WebView (default: false)
	EnableZoom bool

	// UserAgent sets a custom user agent string
	UserAgent string

	// BackgroundColour sets the background colour of the WebView
	BackgroundColour RGBA

	// DisableHardwareAcceleration disables hardware acceleration for the WebView
	DisableHardwareAcceleration bool
}
