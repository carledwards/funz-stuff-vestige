package main

import "math"

// What waits on the last two decks.

const (
	mitesAtOnce = 4
	mitesInAll  = 9 // from each nest; then it is spent, but still in the way
)

func (g *Game) left(k *Kind) (n int) {
	for _, e := range g.Enemies {
		if e.Kind == k && e.Dead == 0 {
			n++
		}
	}
	return n
}

// hatch is a nest's turn: while you are within reach on foot, more keep coming.
func (g *Game) hatch(e *Enemy, dt float64) {
	if n := g.walk(e.At); n < 0 || n > 12 || e.Rest > 0 || e.Called >= mitesInAll || e.Wind == 0 && g.left(mite) >= mitesAtOnce {
		return
	}
	if e.Wind += dt; e.Wind < e.Windup {
		return
	}
	e.Wind, e.Rest, e.Moved = 0, e.Rests, 0.5
	e.Called++
	d := max(0.1, flat(e.At, g.At))
	x, y := e.At.x+(g.At.x-e.At.x)/d*0.4, e.At.y+(g.At.y-e.At.y)/d*0.4
	if c := g.L.Over(x, y); c.Solid || c.Door != nil {
		x, y = e.At.x, e.At.y
	}
	g.add(mite, x, y).Awake = true
	g.Faced++
}

func (g *Game) nestGone() {
	if n := g.left(nest); n > 0 {
		g.say(plural(n, "nest")+" to go", 3)
		return
	}
	g.Mission = Lift
	g.L.Unlock('X')
	g.say("The lift has power. North, over the ridge", 4)
}

func (g *Game) meet(e *Enemy) {
	e.Guards, e.Awake, e.Rest = false, true, 1.2
	g.Mission = Fight
	g.say("The shepherd", 3)
}

// shepherdTurn: it walks you down, throwing a wide fan and then a tight burst,
// and calls its flock when it is hurt. It hurries as it weakens.
func (g *Game) shepherdTurn(e *Enemy, d float64, sees bool, dt float64) {
	health := float64(e.Life) / float64(e.Kind.Life)
	if e.Called < 2 && health < 1-float64(e.Called+1)/3 {
		e.Called++
		for i := range g.L.Cells {
			if n := &g.L.Cells[i]; n.Ch == 'n' && g.L.Cells[i-g.L.W].Ch == 'y' {
				x, y := g.L.Where(n)
				g.add(mite, float64(x)+0.5, float64(y)+0.5).Awake = true
				g.Faced++
			}
		}
		g.say("It is calling the others", 3)
	}
	if sees && (e.Wind > 0 || e.Rest == 0 && d < 13) {
		if e.Wind += dt; e.Wind < e.Windup {
			return
		}
		e.Wind, e.Rest, e.Side = 0, e.Rests*(0.55+0.45*health), -e.Side
		switch {
		case d < 1.5:
			g.hurt(e.Damage)
		case e.Side > 0:
			for a := -0.6; a < 0.61; a += 0.3 {
				g.shootAt(e.middle(), a)
			}
		default:
			for _, a := range []float64{-0.13, 0, 0.13} {
				g.shootAt(e.middle(), a)
			}
		}
		return
	}
	e.Wind = 0
	if !sees || d > 4 {
		g.chase(e, d, dt)
	} else if d > 1.2 {
		g.wander(e, -(g.At.y-e.At.y)/d*e.Side, (g.At.x-e.At.x)/d*e.Side, dt)
	}
}

// shepherdGone: without it the flock just stops.
func (g *Game) shepherdGone() {
	for _, e := range g.Enemies {
		if e.Kind == mite && e.Dead == 0 {
			e.Dead = 1e-6
			g.Kills++
			g.burst(e.middle(), 8, e.Blood, true)
		}
	}
	g.Bolts = nil
	g.Mission = Pod
	g.L.Unlock('X')
	g.say("It is over. The pod is north", 4)
	g.Kick = math.Max(g.Kick, 0.3)
}
