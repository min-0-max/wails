//go:build linux && cgo && gtk3 && !android && !server && !purego

#ifndef _GNU_SOURCE
#define _GNU_SOURCE
#endif
#include <glib.h>
#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include "mainthread_linux.h"

// A unit of work that one side hands to the other. The side that hands it over
// keeps it on its stack and waits until done is set.
typedef struct wailsWork {
	wailsTask task;
	void *context;
	bool done;
	struct wailsWork *next;
} wailsWork;

typedef struct {
	wailsWork *head;
	wailsWork *tail;
} wailsQueue;

// One lock guards both queues, the done flags and the counters. The main
// thread waits on wailsMainWake and the worker waits on wailsWorkerWake.
static pthread_mutex_t wailsLock = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t wailsMainWake = PTHREAD_COND_INITIALIZER;
static pthread_cond_t wailsWorkerWake = PTHREAD_COND_INITIALIZER;
// Work that the main thread hands to the worker.
static wailsQueue wailsWorkerQueue;
// Calls that the worker forwards to the main thread.
static wailsQueue wailsMainQueue;
// How many waits of the main thread for the worker are open.
static int wailsMainWaits;
// Whether a thread has become the worker.
static bool wailsWorkerStarted;

static __thread bool wailsOnWorker;

static bool wailsOnMainThread(void) {
	return gettid() == getpid();
}

static void wailsQueuePush(wailsQueue *queue, wailsWork *work) {
	work->next = NULL;
	if (queue->tail == NULL) {
		queue->head = work;
	} else {
		queue->tail->next = work;
	}
	queue->tail = work;
}

static wailsWork *wailsQueuePop(wailsQueue *queue) {
	wailsWork *work = queue->head;
	if (work != NULL) {
		queue->head = work->next;
		if (queue->head == NULL) {
			queue->tail = NULL;
		}
	}
	return work;
}

// wailsServe runs the work of queue until the work until is done, or forever
// when until is NULL. The caller holds wailsLock, and wailsServe returns with
// it held. wake is the condition of the calling side and done is the condition
// of the side that waits for the work that wailsServe runs.
static void wailsServe(wailsQueue *queue, pthread_cond_t *wake, pthread_cond_t *done, wailsWork *until) {
	while (until == NULL || !until->done) {
		wailsWork *work = wailsQueuePop(queue);
		if (work == NULL) {
			pthread_cond_wait(wake, &wailsLock);
			continue;
		}
		pthread_mutex_unlock(&wailsLock);
		work->task(work->context);
		pthread_mutex_lock(&wailsLock);
		work->done = true;
		pthread_cond_broadcast(done);
	}
}

bool wailsIsWorkerThread(void) {
	return wailsOnWorker;
}

void wailsWorkerRun(void) {
	if (wailsOnMainThread()) {
		fprintf(stderr, "wails: the main-thread worker was started on the main thread\n");
		abort();
	}
	pthread_mutex_lock(&wailsLock);
	if (wailsWorkerStarted) {
		pthread_mutex_unlock(&wailsLock);
		fprintf(stderr, "wails: a second main-thread worker was started\n");
		abort();
	}
	wailsWorkerStarted = true;
	pthread_mutex_unlock(&wailsLock);
	int failure = pthread_setname_np(pthread_self(), "wails-worker");
	if (failure != 0) {
		fprintf(stderr, "wails: the main-thread worker could not set its name: %s\n", strerror(failure));
		abort();
	}
	wailsOnWorker = true;
	pthread_mutex_lock(&wailsLock);
	wailsServe(&wailsWorkerQueue, &wailsWorkerWake, &wailsMainWake, NULL);
}

void wailsRunOnWorker(const char *entry, wailsTask task, void *context) {
	if (wailsOnWorker) {
		task(context);
		return;
	}
	if (!wailsOnMainThread()) {
		fprintf(stderr, "wails: %s was called on a thread that is neither the main thread nor the main-thread worker\n", entry);
		abort();
	}
	wailsWork work = { .task = task, .context = context };
	pthread_mutex_lock(&wailsLock);
	wailsQueuePush(&wailsWorkerQueue, &work);
	pthread_cond_broadcast(&wailsWorkerWake);
	wailsMainWaits++;
	wailsServe(&wailsMainQueue, &wailsMainWake, &wailsWorkerWake, &work);
	wailsMainWaits--;
	pthread_mutex_unlock(&wailsLock);
}

// A call that a thread other than the main thread and the worker invokes on
// the default main context. The invoking thread keeps it on its stack and
// waits until done is set.
typedef struct {
	wailsTask call;
	void *context;
	GMutex mutex;
	GCond cond;
	gboolean done;
} wailsInvocation;

// wailsInvoke runs an invocation on the thread that runs the default main
// context. It signals while it holds the mutex, so the waiting thread cannot
// clear the mutex and the condition before the signal has completed.
static gboolean wailsInvoke(gpointer data) {
	wailsInvocation *invocation = data;
	invocation->call(invocation->context);
	g_mutex_lock(&invocation->mutex);
	invocation->done = TRUE;
	g_cond_signal(&invocation->cond);
	g_mutex_unlock(&invocation->mutex);
	return G_SOURCE_REMOVE;
}

void wailsRunOnMain(wailsTask call, void *context) {
	if (wailsOnMainThread()) {
		call(context);
		return;
	}
	if (!wailsOnWorker) {
		wailsInvocation invocation = { .call = call, .context = context, .done = FALSE };
		g_mutex_init(&invocation.mutex);
		g_cond_init(&invocation.cond);
		g_main_context_invoke(NULL, wailsInvoke, &invocation);
		g_mutex_lock(&invocation.mutex);
		while (!invocation.done) {
			g_cond_wait(&invocation.cond, &invocation.mutex);
		}
		g_mutex_unlock(&invocation.mutex);
		g_mutex_clear(&invocation.mutex);
		g_cond_clear(&invocation.cond);
		return;
	}
	wailsWork work = { .task = call, .context = context };
	pthread_mutex_lock(&wailsLock);
	if (wailsMainWaits == 0) {
		// The worker runs Go code only for work that the main thread waits
		// for, so a forwarded call always has a main thread that runs it.
		pthread_mutex_unlock(&wailsLock);
		fprintf(stderr, "wails: the worker forwarded a call to the main thread while the main thread does not wait for the worker\n");
		abort();
	}
	wailsQueuePush(&wailsMainQueue, &work);
	pthread_cond_broadcast(&wailsMainWake);
	wailsServe(&wailsWorkerQueue, &wailsWorkerWake, &wailsMainWake, &work);
	pthread_mutex_unlock(&wailsLock);
}
