//go:build js

package main

import (
	"encoding/binary"
	"syscall/js"

	"github.com/gdamore/tcell/v2"
)

// webScreen stands in for a terminal in the browser. It implements the parts
// of tcell.Screen the game uses, writing cells into a buffer that web/term.js
// paints on a canvas. Each cell is three little-endian uint32s: rune,
// foreground and background (0xRRGGBB, with bit 24 of the foreground for bold).
type webScreen struct {
	tcell.Screen // nil: anything not implemented below is not used
	w, h         int
	cells        []byte
	shared       js.Value // the same bytes on the JavaScript side
	events       chan tcell.Event
}

const cellSize = 12

func newWebScreen() *webScreen {
	s := &webScreen{events: make(chan tcell.Event, 64)}
	size := js.Global().Get("term").Call("size")
	s.resize(size.Index(0).Int(), size.Index(1).Int())
	return s
}

func (s *webScreen) resize(w, h int) {
	s.w, s.h = w, h
	s.cells = make([]byte, w*h*cellSize)
	s.shared = js.Global().Get("Uint8Array").New(len(s.cells))
	s.Clear()
}

// post never blocks, because it runs inside browser callbacks.
func (s *webScreen) post(ev tcell.Event) {
	select {
	case s.events <- ev:
	default:
	}
}

func (s *webScreen) ChannelEvents(ch chan<- tcell.Event, quit <-chan struct{}) {
	for {
		select {
		case <-quit:
			return
		case ev := <-s.events:
			select {
			case ch <- ev:
			case <-quit:
				return
			}
		}
	}
}

func (s *webScreen) Size() (int, int) { return s.w, s.h }

func (s *webScreen) SetContent(x, y int, r rune, _ []rune, st tcell.Style) {
	if x < 0 || y < 0 || x >= s.w || y >= s.h {
		return
	}
	fg, bg, attr := st.Decompose()
	f, b := webColor(fg, 0xd0d0d0), webColor(bg, 0x0b0e16)
	if attr&tcell.AttrBold != 0 {
		f |= 1 << 24
	}
	c := s.cells[(y*s.w+x)*cellSize:]
	binary.LittleEndian.PutUint32(c, uint32(r))
	binary.LittleEndian.PutUint32(c[4:], f)
	binary.LittleEndian.PutUint32(c[8:], b)
}

func webColor(c tcell.Color, unset uint32) uint32 {
	if h := c.Hex(); h >= 0 {
		return uint32(h)
	}
	return unset
}

func (s *webScreen) Clear() {
	for y := 0; y < s.h; y++ {
		for x := 0; x < s.w; x++ {
			s.SetContent(x, y, ' ', nil, tcell.StyleDefault)
		}
	}
}

func (s *webScreen) Show() {
	js.CopyBytesToJS(s.shared, s.cells)
	js.Global().Get("term").Call("paint", s.w, s.h, s.shared)
}

func (s *webScreen) Sync() {}

// listen publishes window.game, which web/term.js calls with browser events.
// onKey reports whether the game used the key, so the browser can have the rest.
func (s *webScreen) listen(onKey func(name string, down, ctrl bool) bool, onStick func(x, y float64), onLook func(x float64), onBlur func()) {
	js.Global().Set("game", map[string]any{
		"resize": js.FuncOf(func(_ js.Value, a []js.Value) any {
			s.resize(a[0].Int(), a[1].Int())
			s.post(tcell.NewEventResize(s.w, s.h))
			return nil
		}),
		"key": js.FuncOf(func(_ js.Value, a []js.Value) any {
			return onKey(a[0].String(), a[1].Bool(), a[2].Bool())
		}),
		"stick": js.FuncOf(func(_ js.Value, a []js.Value) any {
			onStick(a[0].Float(), a[1].Float())
			return nil
		}),
		"look": js.FuncOf(func(_ js.Value, a []js.Value) any {
			onLook(a[0].Float())
			return nil
		}),
		"blur": js.FuncOf(func(js.Value, []js.Value) any {
			onBlur()
			return nil
		}),
	})
}
