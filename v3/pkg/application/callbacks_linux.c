//go:build linux && cgo && gtk3 && !android && !server && !purego

#include <gtk/gtk.h>
#include <stdint.h>
#include <webkit2/webkit2.h>
#include "mainthread_linux.h"

// GTK, GDK and WebKit reach Go only through these functions. Each one runs its
// Go handler with wailsRunOnWorker, so that a signal which GTK or WebKit emits
// on the main thread runs its Go code on the worker while the main thread
// waits in C, and an answer that the emitter expects is returned
// synchronously. A pointer argument stays valid during the call, because the
// emission waits for it. The Go handlers have the name of their function with
// the prefix go, and each function has a record of its arguments and its
// answer and a task that calls the Go handler with that record.
extern void goDispatchOnMainThreadCallback(unsigned int id);
extern void goActivateLinux(gpointer data);
extern void goHandleMenuDestroy(void *widget, void *data);
extern void goHandleClick(void *widget);
extern gboolean goHandleConfigureEvent(GtkWidget *widget, GdkEventConfigure *event, uintptr_t data);
extern gboolean goHandleDeleteEvent(GtkWidget *widget, GdkEvent *event, uintptr_t data);
extern gboolean goHandleFocusEvent(GtkWidget *widget, GdkEvent *event, uintptr_t data);
extern gboolean goHandlePermissionRequest(WebKitWebView *webview, WebKitPermissionRequest *request, uintptr_t data);
extern void goHandleLoadChanged(WebKitWebView *webview, WebKitLoadEvent event, uintptr_t data);
extern gboolean goOnButtonEvent(GtkWidget *widget, GdkEventButton *event, uintptr_t data);
extern gboolean goOnMenuButtonEvent(GtkWidget *widget, GdkEventButton *event, uintptr_t data);
extern void goOnDragEnter(gpointer data);
extern void goOnDragLeave(gpointer data);
extern void goOnDragOver(gint x, gint y, gpointer data);
extern void goOnUriList(char **extracted, gint x, gint y, gpointer data);
extern gboolean goOnKeyReleaseEvent(GtkWidget *widget, GdkEventKey *event, uintptr_t data);
extern gboolean goOnKeyPressEvent(GtkWidget *widget, GdkEventKey *event, uintptr_t data);
extern void goOnProcessRequest(WebKitURISchemeRequest *request, uintptr_t data);
extern void goSendMessageToBackend(WebKitUserContentManager *contentManager, WebKitJavascriptResult *result, void *data);
extern void goApplicationEnded(GApplication *application, int status);

typedef struct {
	unsigned int id;
} DispatchOnMainThreadCallbackCall;

static void dispatchOnMainThreadCallbackTask(void *context) {
	DispatchOnMainThreadCallbackCall *call = context;
	goDispatchOnMainThreadCallback(call->id);
}

void dispatchOnMainThreadCallback(unsigned int id) {
	DispatchOnMainThreadCallbackCall call = { id };
	wailsRunOnWorker("dispatchOnMainThreadCallback", dispatchOnMainThreadCallbackTask, &call);
}

typedef struct {
	gpointer data;
} ActivateLinuxCall;

static void activateLinuxTask(void *context) {
	ActivateLinuxCall *call = context;
	goActivateLinux(call->data);
}

void activateLinux(gpointer data) {
	ActivateLinuxCall call = { data };
	wailsRunOnWorker("activateLinux", activateLinuxTask, &call);
}

typedef struct {
	void *widget;
	void *data;
} HandleMenuDestroyCall;

static void handleMenuDestroyTask(void *context) {
	HandleMenuDestroyCall *call = context;
	goHandleMenuDestroy(call->widget, call->data);
}

void handleMenuDestroy(void *widget, void *data) {
	HandleMenuDestroyCall call = { widget, data };
	wailsRunOnWorker("handleMenuDestroy", handleMenuDestroyTask, &call);
}

typedef struct {
	void *widget;
} HandleClickCall;

static void handleClickTask(void *context) {
	HandleClickCall *call = context;
	goHandleClick(call->widget);
}

void handleClick(void *widget) {
	HandleClickCall call = { widget };
	wailsRunOnWorker("handleClick", handleClickTask, &call);
}

typedef struct {
	GtkWidget *widget;
	GdkEventConfigure *event;
	uintptr_t data;
	gboolean result;
} HandleConfigureEventCall;

static void handleConfigureEventTask(void *context) {
	HandleConfigureEventCall *call = context;
	call->result = goHandleConfigureEvent(call->widget, call->event, call->data);
}

gboolean handleConfigureEvent(GtkWidget *widget, GdkEventConfigure *event, uintptr_t data) {
	HandleConfigureEventCall call = { widget, event, data };
	wailsRunOnWorker("handleConfigureEvent", handleConfigureEventTask, &call);
	return call.result;
}

typedef struct {
	GtkWidget *widget;
	GdkEvent *event;
	uintptr_t data;
	gboolean result;
} HandleDeleteEventCall;

static void handleDeleteEventTask(void *context) {
	HandleDeleteEventCall *call = context;
	call->result = goHandleDeleteEvent(call->widget, call->event, call->data);
}

gboolean handleDeleteEvent(GtkWidget *widget, GdkEvent *event, uintptr_t data) {
	HandleDeleteEventCall call = { widget, event, data };
	wailsRunOnWorker("handleDeleteEvent", handleDeleteEventTask, &call);
	return call.result;
}

typedef struct {
	GtkWidget *widget;
	GdkEvent *event;
	uintptr_t data;
	gboolean result;
} HandleFocusEventCall;

static void handleFocusEventTask(void *context) {
	HandleFocusEventCall *call = context;
	call->result = goHandleFocusEvent(call->widget, call->event, call->data);
}

gboolean handleFocusEvent(GtkWidget *widget, GdkEvent *event, uintptr_t data) {
	HandleFocusEventCall call = { widget, event, data };
	wailsRunOnWorker("handleFocusEvent", handleFocusEventTask, &call);
	return call.result;
}

typedef struct {
	WebKitWebView *webview;
	WebKitPermissionRequest *request;
	uintptr_t data;
	gboolean result;
} HandlePermissionRequestCall;

static void handlePermissionRequestTask(void *context) {
	HandlePermissionRequestCall *call = context;
	call->result = goHandlePermissionRequest(call->webview, call->request, call->data);
}

gboolean handlePermissionRequest(WebKitWebView *webview, WebKitPermissionRequest *request, uintptr_t data) {
	HandlePermissionRequestCall call = { webview, request, data };
	wailsRunOnWorker("handlePermissionRequest", handlePermissionRequestTask, &call);
	return call.result;
}

typedef struct {
	WebKitWebView *webview;
	WebKitLoadEvent event;
	uintptr_t data;
} HandleLoadChangedCall;

static void handleLoadChangedTask(void *context) {
	HandleLoadChangedCall *call = context;
	goHandleLoadChanged(call->webview, call->event, call->data);
}

void handleLoadChanged(WebKitWebView *webview, WebKitLoadEvent event, uintptr_t data) {
	HandleLoadChangedCall call = { webview, event, data };
	wailsRunOnWorker("handleLoadChanged", handleLoadChangedTask, &call);
}

typedef struct {
	GtkWidget *widget;
	GdkEventButton *event;
	uintptr_t data;
	gboolean result;
} OnButtonEventCall;

static void onButtonEventTask(void *context) {
	OnButtonEventCall *call = context;
	call->result = goOnButtonEvent(call->widget, call->event, call->data);
}

gboolean onButtonEvent(GtkWidget *widget, GdkEventButton *event, uintptr_t data) {
	OnButtonEventCall call = { widget, event, data };
	wailsRunOnWorker("onButtonEvent", onButtonEventTask, &call);
	return call.result;
}

typedef struct {
	GtkWidget *widget;
	GdkEventButton *event;
	uintptr_t data;
	gboolean result;
} OnMenuButtonEventCall;

static void onMenuButtonEventTask(void *context) {
	OnMenuButtonEventCall *call = context;
	call->result = goOnMenuButtonEvent(call->widget, call->event, call->data);
}

gboolean onMenuButtonEvent(GtkWidget *widget, GdkEventButton *event, uintptr_t data) {
	OnMenuButtonEventCall call = { widget, event, data };
	wailsRunOnWorker("onMenuButtonEvent", onMenuButtonEventTask, &call);
	return call.result;
}

typedef struct {
	gpointer data;
} OnDragEnterCall;

static void onDragEnterTask(void *context) {
	OnDragEnterCall *call = context;
	goOnDragEnter(call->data);
}

void onDragEnter(gpointer data) {
	OnDragEnterCall call = { data };
	wailsRunOnWorker("onDragEnter", onDragEnterTask, &call);
}

typedef struct {
	gpointer data;
} OnDragLeaveCall;

static void onDragLeaveTask(void *context) {
	OnDragLeaveCall *call = context;
	goOnDragLeave(call->data);
}

void onDragLeave(gpointer data) {
	OnDragLeaveCall call = { data };
	wailsRunOnWorker("onDragLeave", onDragLeaveTask, &call);
}

typedef struct {
	gint x;
	gint y;
	gpointer data;
} OnDragOverCall;

static void onDragOverTask(void *context) {
	OnDragOverCall *call = context;
	goOnDragOver(call->x, call->y, call->data);
}

void onDragOver(gint x, gint y, gpointer data) {
	OnDragOverCall call = { x, y, data };
	wailsRunOnWorker("onDragOver", onDragOverTask, &call);
}

typedef struct {
	char **extracted;
	gint x;
	gint y;
	gpointer data;
} OnUriListCall;

static void onUriListTask(void *context) {
	OnUriListCall *call = context;
	goOnUriList(call->extracted, call->x, call->y, call->data);
}

void onUriList(char **extracted, gint x, gint y, gpointer data) {
	OnUriListCall call = { extracted, x, y, data };
	wailsRunOnWorker("onUriList", onUriListTask, &call);
}

typedef struct {
	GtkWidget *widget;
	GdkEventKey *event;
	uintptr_t data;
	gboolean result;
} OnKeyReleaseEventCall;

static void onKeyReleaseEventTask(void *context) {
	OnKeyReleaseEventCall *call = context;
	call->result = goOnKeyReleaseEvent(call->widget, call->event, call->data);
}

gboolean onKeyReleaseEvent(GtkWidget *widget, GdkEventKey *event, uintptr_t data) {
	OnKeyReleaseEventCall call = { widget, event, data };
	wailsRunOnWorker("onKeyReleaseEvent", onKeyReleaseEventTask, &call);
	return call.result;
}

typedef struct {
	GtkWidget *widget;
	GdkEventKey *event;
	uintptr_t data;
	gboolean result;
} OnKeyPressEventCall;

static void onKeyPressEventTask(void *context) {
	OnKeyPressEventCall *call = context;
	call->result = goOnKeyPressEvent(call->widget, call->event, call->data);
}

gboolean onKeyPressEvent(GtkWidget *widget, GdkEventKey *event, uintptr_t data) {
	OnKeyPressEventCall call = { widget, event, data };
	wailsRunOnWorker("onKeyPressEvent", onKeyPressEventTask, &call);
	return call.result;
}

typedef struct {
	WebKitURISchemeRequest *request;
	uintptr_t data;
} OnProcessRequestCall;

static void onProcessRequestTask(void *context) {
	OnProcessRequestCall *call = context;
	goOnProcessRequest(call->request, call->data);
}

void onProcessRequest(WebKitURISchemeRequest *request, uintptr_t data) {
	OnProcessRequestCall call = { request, data };
	wailsRunOnWorker("onProcessRequest", onProcessRequestTask, &call);
}

typedef struct {
	WebKitUserContentManager *contentManager;
	WebKitJavascriptResult *result;
	void *data;
} SendMessageToBackendCall;

static void sendMessageToBackendTask(void *context) {
	SendMessageToBackendCall *call = context;
	goSendMessageToBackend(call->contentManager, call->result, call->data);
}

void sendMessageToBackend(WebKitUserContentManager *contentManager, WebKitJavascriptResult *result, void *data) {
	SendMessageToBackendCall call = { contentManager, result, data };
	wailsRunOnWorker("sendMessageToBackend", sendMessageToBackendTask, &call);
}

typedef struct {
	GApplication *application;
	int status;
} ApplicationEndedCall;

static void applicationEndedTask(void *context) {
	ApplicationEndedCall *call = context;
	goApplicationEnded(call->application, call->status);
}

void applicationEnded(GApplication *application, int status) {
	ApplicationEndedCall call = { application, status };
	wailsRunOnWorker("applicationEnded", applicationEndedTask, &call);
}
