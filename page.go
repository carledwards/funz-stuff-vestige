package main

import "github.com/gdamore/tcell/v2"

// page collects a whole frame before any of it reaches the screen. tcell sends
// a cell again whenever its character changes, even if it changes back, so words
// laid over the picture would otherwise be sent, and flicker, on every frame.
type page struct {
	tcell.Screen
	w, h  int
	cells []pageCell
}

type pageCell struct {
	ch    rune // 0 where nothing was drawn
	style tcell.Style
}

// begin starts a new frame for a screen.
func (p *page) begin(s tcell.Screen) {
	p.Screen = s
	p.w, p.h = s.Size()
	if len(p.cells) != p.w*p.h {
		p.cells = make([]pageCell, p.w*p.h)
	}
	clear(p.cells)
}

// Clear blanks the frame being built, and leaves the screen alone.
func (p *page) Clear() {
	for i := range p.cells {
		p.cells[i] = pageCell{' ', tcell.StyleDefault}
	}
}

func (p *page) SetContent(x, y int, ch rune, _ []rune, style tcell.Style) {
	if x >= 0 && y >= 0 && x < p.w && y < p.h {
		p.cells[y*p.w+x] = pageCell{ch, style}
	}
}

// Show puts each cell on the screen once.
func (p *page) Show() {
	for i, c := range p.cells {
		if c.ch != 0 {
			p.Screen.SetContent(i%p.w, i/p.w, c.ch, noExtras, c.style)
		}
	}
	p.Screen.Show()
}

// frame is the one being built.
var frame page
