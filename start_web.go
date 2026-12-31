//go:build js

package main

import (
	"syscall/js"
	"time"
)

// start runs the game in a browser. Quitting goes back to the title screen.
func start(int) error {
	s := newWebScreen()
	touch = js.Global().Get("term").Get("touch").Bool()
	mouse = !touch
	deck := min(len(decks)-1, max(0, js.Global().Get("term").Get("deck").Int()-4))
	keys := make(chan Key, 64)
	send := func(k Key) {
		select {
		case keys <- k:
		default: // never block a browser callback
		}
	}
	s.listen(func(name string, down, ctrl bool) bool {
		cmd := webCmd(name)
		if cmd == CmdNone || ctrl && down {
			return false
		}
		send(Key{Cmd: cmd, Release: !down})
		return true
	}, func(x, y float64) { send(Key{Cmd: CmdStick, X: x, Y: y}) },
		func(x float64) { send(Key{Cmd: CmdLook, X: x}) }, func() { send(Key{Cmd: CmdBlur}) })
	for {
		run(s, keys, time.Now().UnixNano(), deck)
	}
}

// webCmd maps the browser's name for a key.
func webCmd(name string) Cmd {
	switch name {
	case "ArrowLeft":
		return CmdLeft
	case "ArrowRight":
		return CmdRight
	case "ArrowUp":
		return CmdForward
	case "ArrowDown":
		return CmdBack
	case "Shift":
		return CmdJump
	case "Enter":
		return CmdUse
	case "Escape":
		return CmdPause
	case "Tap":
		return CmdTap
	}
	if r := []rune(name); len(r) == 1 {
		return runeCmd(r[0])
	}
	return CmdNone
}

var shownResting = false

// showResting tells the page whether a run is going on, so that it can show
// the controls that would only get in the way during one.
func showResting(now bool) {
	if now != shownResting {
		shownResting = now
		js.Global().Get("term").Call("resting", now)
	}
}

// halveWhenSlow is off: browsers drop late frames themselves.
const halveWhenSlow = false

// newFrames follows the browser's own drawing schedule, which is smoother than
// a timer and pauses the game while its tab is hidden.
func newFrames(time.Duration) (frames <-chan time.Time, stop func()) {
	ch, stopped := make(chan time.Time, 1), false
	var tick js.Func
	tick = js.FuncOf(func(js.Value, []js.Value) any {
		if stopped {
			tick.Release()
			return nil
		}
		select {
		case ch <- time.Now():
		default:
		}
		js.Global().Call("requestAnimationFrame", tick)
		return nil
	})
	js.Global().Call("requestAnimationFrame", tick)
	return ch, func() { stopped = true }
}
