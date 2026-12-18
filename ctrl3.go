// ctrl3.go — run a command when Ctrl is tapped three times in a row (X11).
// Pure Go, no cgo: builds a fully static binary.
package main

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
	keycode byte
	isCtrl  bool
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
	if len(os.Args) > 1 {
		command = os.Args[1:] // optional: ctrl3 <command> [args...]
	}

	x, err := dialDisplay(os.Getenv("DISPLAY"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "ctrl3:", err)
		os.Exit(1)
	}
	defer x.conn.Close()

	ctrlCodes, err := x.ctrlKeycodes()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ctrl3:", err)
		os.Exit(1)
	}
	isCtrlCode := func(k byte) bool {
		for _, c := range ctrlCodes {
			if c == k {
				return true
			}
		}
		return false
	}

	events := make(chan keyEvent, 64)
	recErr := make(chan error, 1)
	go func() {
		recErr <- x.recordKeyEvents(func(press bool, keycode byte) {
			select {
			case events <- keyEvent{press: press, keycode: keycode, isCtrl: isCtrlCode(keycode)}:
			default: // never stall the X socket reader
			}
		})
	}()

	ctrlDown := map[byte]bool{}
	otherDown := map[byte]bool{}
	pure := map[byte]bool{}
	var taps []time.Time

	for {
		select {
		case err := <-recErr:
			if err != nil {
				fmt.Fprintln(os.Stderr, "ctrl3:", err)
				os.Exit(1)
			}
			return
		case ev := <-events:
			if ev.press {
				if ev.isCtrl {
					ctrlDown[ev.keycode] = true
					if len(otherDown) == 0 {
						pure[ev.keycode] = true // clean Ctrl tap so far
					}
				} else {
					otherDown[ev.keycode] = true
					taps = nil             // real key pressed → not a tap
					pure = map[byte]bool{} // Ctrl is part of a chord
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
}
