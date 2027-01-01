package main

import (
	"math"
	"testing"
)

// on is a game on one of the later decks, with nobody else about.
func on(deck int, x, y, angle float64) *Game {
	g := NewGame(1)
	g.first = deck
	g.Start()
	g.Enemies = nil
	g.At, g.Angle = vec{x, y, g.L.Over(x, y).stand()}, angle
	return g
}

func TestTheSidesAreJoined(t *testing.T) {
	g := on(2, 1.5, 9.5, west)
	press(g, CmdForward, 60)
	if g.At.x < 28 || g.At.x > 31.9 || g.At.y != 9.5 {
		t.Errorf("walking out west came in at %.1f, %.1f", g.At.x, g.At.y)
	}
	// In a folded room you see, shoot and are hunted straight through.
	g = on(3, 1.5, 11, west)
	e := sleeper(g, skitter, 29.5, 11)
	e.Rest = 1e9
	ticks(g, 1)
	if g.inSights(30) != e {
		t.Fatal("can't see through the fold")
	}
	g.Fire()
	if e.Life == skitter.Life {
		t.Error("the shot didn't go through")
	}
	far := flat(e.At, g.At)
	if ticks(g, 30); far > 5 || flat(e.At, g.At) > far-0.3 {
		t.Errorf("it went from %.1f to %.1f away", far, flat(e.At, g.At))
	}
	e.Dead = 1
	g.Shield = 100
	g.Bolts = []Bolt{{vec{28, 11, 0.5}, vec{boltSpeed, 0, 0}}}
	if ticks(g, 80); g.Shield == 100 {
		t.Error("a bolt didn't come round behind us")
	}
	cv := &Canvas{}
	cv.Resize(100, 56)
	pixels := func() int {
		cv.Draw(g)
		with := append([]Color{}, cv.Pix...)
		keep := g.Enemies
		g.Enemies = nil
		cv.Draw(g)
		g.Enemies = keep
		n := 0
		for i := range with {
			if with[i] != cv.Pix[i] {
				n++
			}
		}
		return n
	}
	e.Dead, e.At, g.Angle = 0, vec{29.5, 11, 0}, west
	g.At, g.Tilt = vec{1.5, 11, 0}, 0
	if n := pixels(); n < 30 {
		t.Errorf("only %d pixels of it show through the fold", n)
	}
	// A door must not close on someone the fold has moved.
	g = on(2, 2.5, 9.5, west)
	e = sleeper(g, warden, 22.5, 9.5)
	g.L.At(22, 9).Door.Push()
	for i := 0; i < 60*8; i++ {
		e.At = vec{22.5, 9.5, 0}
		e.Awake = false
		g.L.Tick(0, func(int, int) bool { return false })
		g.Tick(dt)
	}
	if g.L.At(22, 9).Door.Open < 0.5 {
		t.Error("the door shut on a warden")
	}
}

func TestNests(t *testing.T) {
	g := on(2, 15.5, 13.5, south)
	e := sleeper(g, nest, 15.5, 7.5)
	e.Awake = true
	most := 0
	for i := 0; i < 60*60; i++ {
		g.Shield = 100
		for _, m := range g.Enemies {
			m.Rest = min(m.Rest, 0.5) // hatch as fast as it can
		}
		g.Tick(dt)
		most = max(most, g.left(mite))
		if i%600 == 599 { // make room for more
			for _, m := range g.Enemies {
				if m.Kind == mite {
					m.Dead = 1
				}
			}
		}
	}
	if most != mitesAtOnce {
		t.Errorf("%d mites at once", most)
	}
	if e.Called != mitesInAll {
		t.Errorf("hatched %d", e.Called)
	}
	if e.At.x != 15.5 || e.At.y != 7.5 {
		t.Error("the nest walked off")
	}
	other := sleeper(g, nest, 2.5, 12.5)
	g.wound(e, 1000)
	if g.Mission != Nests || g.L.At(15, 4).Door.Open > 0 {
		t.Error("one nest shouldn't be enough")
	}
	g.wound(other, 1000)
	ticks(g, 60)
	if g.Mission != Lift || g.L.At(15, 4).Door.Open < 1 {
		t.Error("the lift should open")
	}
}

func TestShepherd(t *testing.T) {
	g := on(3, 15.5, 15.5, north)
	e := g.add(shepherd, 15.5, 8.5)
	if ticks(g, 120); e.Awake || g.Mission != Bridge {
		t.Error("it should wait on the bridge")
	}
	g.At = vec{15.5, 12.5, 0}
	fan, tight := false, false
	for i := 0; i < 60*12; i++ {
		g.Shield = 100
		before := len(g.Bolts)
		g.Tick(dt)
		n := len(g.Bolts) - before
		fan, tight = fan || n == 5, tight || n == 3
	}
	if g.Mission != Fight || !fan || !tight {
		t.Errorf("mission %d, fan %v, burst %v", g.Mission, fan, tight)
	}
	g.wound(e, shepherd.Life*2/5)
	if ticks(g, 2); g.left(mite) != 2 {
		t.Errorf("%d answered its call", g.left(mite))
	}
	g.wound(e, 1e6)
	if g.Shield = 100; g.left(mite) != 0 || g.Mission != Pod {
		t.Error("the flock should stop with it")
	}
	if ticks(g, 60); g.Mode != Playing || g.L.At(15, 3).Door.Open < 1 {
		t.Error("the way to the pod should open")
	}
	// Shooting it from the doorway wakes it.
	g = on(3, 15.5, 13.5, north)
	e = g.add(shepherd, 15.5, 8.5)
	if g.wound(e, 1); e.Guards {
		t.Error("it stood there and took it")
	}
}

func TestStartingLateIsFair(t *testing.T) {
	for deck := 2; deck < len(decks); deck++ {
		g := NewGame(1)
		g.first = deck
		g.Start()
		if !g.HasRifle || g.Nades < 4 || g.Spare < 60 {
			t.Errorf("deck %d: rifle %v, %d grenades, %d spare", deck+4, g.HasRifle, g.Nades, g.Spare)
		}
		if math.Abs(g.At.x-decks[deck].Start.x) > 0.01 {
			t.Error("moved at the start")
		}
	}
}
