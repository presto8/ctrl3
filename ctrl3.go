// ctrl3.go — run a command when Ctrl is tapped three times in a row (X11).
// Build: go build -o ctrl3 ctrl3.go   (needs libxtst-dev and libx11-dev to compile)
package main

/*
#cgo LDFLAGS: -lXtst -lX11 -lpthread
#include <X11/Xlib.h>
#include <X11/extensions/record.h>
#include <X11/keysym.h>
#include <pthread.h>

extern void goKeyEvent(int press, unsigned int keycode, int isCtrl);

static Display *rec_display;
static XRecordContext rec_ctx;
static XRecordRange *rec_range;
static int ctrl_codes[2];

static void on_record(XPointer closure, XRecordInterceptData *d) {
    if (d->category == XRecordFromServer) {
        XEvent *ev = (XEvent *)d->data;
        if (ev->type == KeyPress || ev->type == KeyRelease) {
            XKeyEvent *ke = (XKeyEvent *)d->data;
            int kc = ke->keycode;
            int is_ctrl = (kc == ctrl_codes[0] || kc == ctrl_codes[1]);
            goKeyEvent(ev->type == KeyPress, (unsigned int)kc, is_ctrl);
        }
    }
    XRecordFreeData(d);
}

static void *record_thread(void *arg) {
    XRecordEnableContext(rec_display, rec_ctx, on_record, NULL);
    return NULL;
}

static int record_start(void) {
    XInitThreads();
    rec_display = XOpenDisplay(NULL);
    if (!rec_display) return 1;

    ctrl_codes[0] = XKeysymToKeycode(rec_display, XK_Control_L);
    ctrl_codes[1] = XKeysymToKeycode(rec_display, XK_Control_R);

    rec_range = XRecordAllocRange();
    if (!rec_range) return 2;
    rec_range->device_events.first = KeyPress;
    rec_range->device_events.last = KeyRelease;

    XRecordClientSpec spec = XRecordAllClients;
    rec_ctx = XRecordCreateContext(rec_display, 0, &spec, 1, &rec_range, 1);
    if (!rec_ctx) return 3;

    XSync(rec_display, False);

    pthread_t th;
    if (pthread_create(&th, NULL, record_thread, NULL) != 0) return 4;
    pthread_detach(th);
    return 0;
}
*/
import "C"

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

const (
	tapsNeeded = 3
	window     = 600 * time.Millisecond
)

var command = []string{"notify-send", "Ctrl×3", "Three Ctrl taps detected!"}

type keyEvent struct {
	press   bool
	keycode uint
	isCtrl  bool
}

var events = make(chan keyEvent, 64)

//export goKeyEvent
func goKeyEvent(press C.int, keycode C.uint, isCtrl C.int) {
	select {
	case events <- keyEvent{press: press != 0, keycode: uint(keycode), isCtrl: isCtrl != 0}:
	default: // never block the X record thread
	}
}

func fire() {
	cmd := exec.Command(command[0], command[1:]...)
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "launch failed:", err)
		return
	}
	go cmd.Wait()
}

func main() {
	if code := C.record_start(); code != 0 {
		fmt.Fprintf(os.Stderr, "record_start failed (code %d) — is DISPLAY set?\n", int(code))
		os.Exit(1)
	}

	ctrlDown := map[uint]bool{}
	otherDown := map[uint]bool{}
	pure := map[uint]bool{}
	var taps []time.Time

	for ev := range events {
		if ev.press {
			if ev.isCtrl {
				ctrlDown[ev.keycode] = true
				if len(otherDown) == 0 {
					pure[ev.keycode] = true // clean Ctrl tap so far
				}
			} else {
				otherDown[ev.keycode] = true
				taps = nil             // real key pressed → not a tap
				pure = map[uint]bool{} // Ctrl is part of a chord
			}
			continue
		}

		// KeyRelease
		if ev.isCtrl {
			delete(ctrlDown, ev.keycode)
			if pure[ev.keycode] {
				delete(pure, ev.keycode)
				if len(ctrlDown) == 0 && len(otherDown) == 0 {
					now := time.Now()
					if len(taps) > 0 && now.Sub(taps[len(taps)-1]) > window {
						taps = nil
					}
					taps = append(taps, now)
					if len(taps) >= tapsNeeded {
						taps = nil
						go fire()
					}
				}
			}
		} else {
			delete(otherDown, ev.keycode)
		}
	}
}
