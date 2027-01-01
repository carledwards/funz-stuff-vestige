package main

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

// counting notices characters that change on their way to the screen.
type counting struct {
	tcell.Screen
	last    map[[2]int]rune
	changes int
}

func (c *counting) SetContent(x, y int, ch rune, more []rune, st tcell.Style) {
	if c.last[[2]int{x, y}] != ch {
		c.changes++
	}
	c.last[[2]int{x, y}] = ch
	c.Screen.SetContent(x, y, ch, more, st)
}

func (c *counting) Clear() {
	c.changes++
	c.Screen.Clear()
}

// Words that stay the same must not be sent to the terminal again.
func TestWordsDontFlicker(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	sim.SetSize(100, 30)
	s := &counting{Screen: sim, last: map[[2]int]rune{}}
	g := NewGame(1)
	cv := &Canvas{}
	draw(s, cv, g)
	s.changes = 0
	if draw(s, cv, g); s.changes > 0 {
		t.Errorf("%d characters changed in a frame where nothing did", s.changes)
	}
}
