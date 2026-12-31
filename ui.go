package main

import (
	"math"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

// pacer turns uneven frame times into an even number of game steps. It follows
// real time, so a slow frame never slows the game down.
type pacer struct {
	last  time.Time
	owed  time.Duration // time not yet stepped
	drift time.Duration // how far rounding has strayed from the real clock
}

// steps returns how many steps are due. Frame times close to a multiple of half
// a step count as exactly that: some browsers round their clocks to whole
// milliseconds, and following every wobble would step 0 times on one frame and
// twice on the next, which looks choppy at any frame rate.
func (p *pacer) steps(now time.Time, step time.Duration) (n int) {
	dt := min(now.Sub(p.last), 6*step)
	p.last = now
	even := dt.Round(step / 2)
	if stray := dt - even; even > 0 && stray.Abs() < step/6 {
		p.drift += stray
		dt = even
		if p.drift.Abs() > step*2/3 {
			dt, p.drift = dt+p.drift, 0
		}
	}
	p.owed += dt
	for ; p.owed >= step/2; p.owed -= step {
		n++
	}
	return n
}

// redraw decides which frames are worth drawing, so that a game nobody is
// playing doesn't keep the processor busy or drain a phone.
type redraw struct {
	dirty  bool      // something was pressed or resized since the last picture
	step   int       // which picture that was, at restRate a second
	active time.Time // last press, or last moment of a run
}

// restRate is how many pictures a second the still screens get.
const restRate = 20

// restAfter is how long they stay lively untouched.
const restAfter = 15 * time.Second

func (r *redraw) touch(now time.Time) { r.dirty, r.active = true, now }

func resting(g *Game) bool { return g.Paused || g.Mode != Playing }

// asleep reports whether nothing will change until the next press.
func (r *redraw) asleep(g *Game, now time.Time) bool {
	return resting(g) && !r.dirty && (g.Paused || now.Sub(r.active) >= restAfter)
}

// due is always true during a run. The other screens are
// drawn less often, and a paused game not at all, as its time stops.
func (r *redraw) due(g *Game, now time.Time) bool {
	if !resting(g) {
		r.active = now
	}
	if r.asleep(g, now) {
		return false
	}
	step := int(g.Time * restRate)
	if resting(g) && !r.dirty && step == r.step {
		return false
	}
	r.dirty, r.step = false, step
	return true
}

func rgb(c Color) tcell.Color {
	// Rounding to steps of 4 is invisible but means far fewer cells change
	// between frames, so less is sent to the terminal.
	q := func(v float64) int32 { return min(255, max(0, int32(v)&^3)) }
	return tcell.NewRGBColor(q(c.R), q(c.G), q(c.B))
}

// noExtras goes with every cell we draw. Given nil instead, tcell 2.7 takes each
// cell as changed and sends the whole screen again every frame.
var noExtras = []rune{}

func text(s tcell.Screen, x, y int, str string, st tcell.Style) {
	for _, r := range str {
		s.SetContent(x, y, r, noExtras, st)
		x++
	}
}

// litPanel draws centred lines in a box with marquee lights around it.
func litPanel(s tcell.Screen, cx, y int, st tcell.Style, now float64, lines ...string) {
	w, h := panelWidth(lines), len(lines)+2
	// Widen until the chase pattern fits a whole number of times.
	for w%2 == 0 || len(perimeter(w, h))%chaseGap != 0 {
		w++
	}
	drawPanel(s, cx, y, w, st, lines)
	chaseLights(s, cx-w/2, y, w, h, st, now)
}

func panelWidth(lines []string) int {
	w := 0
	for _, l := range lines {
		w = max(w, len([]rune(l)))
	}
	return w + 4
}

func drawPanel(s tcell.Screen, cx, y, w int, st tcell.Style, lines []string) {
	for i := 0; i < len(lines)+2; i++ {
		text(s, cx-w/2, y+i, strings.Repeat(" ", w), st)
	}
	for i, l := range lines {
		text(s, cx-w/2+(w-len([]rune(l)))/2, y+1+i, l, st)
	}
}

const (
	chaseGap   = 4    // one bright bulb in every four
	chaseSpeed = 11.0 // bulbs per second
	chaseHue   = 0.15 // trips round the colour wheel per second
)

// chaseLights runs arcade marquee bulbs clockwise around the edge of a panel.
func chaseLights(s tcell.Screen, x, y, w, h int, st tcell.Style, now float64) {
	bulbs := perimeter(w, h)
	step := int(now * chaseSpeed)
	for i, b := range bulbs {
		behind := ((step-i)%chaseGap + chaseGap) % chaseGap // 0 is the bright one
		glow := [chaseGap]float64{1, 0.5, 0.25, 0.14}[behind]
		col := hue(float64(i)/float64(len(bulbs)) - now*chaseHue).mul(glow)
		if behind == 0 {
			col = col.mix(colWhite, 0.25)
		}
		s.SetContent(x+b[0], y+b[1], '●', noExtras, st.Foreground(rgb(col)))
	}
}

// perimeter lists bulb positions clockwise from the top left. Cells are twice
// as tall as they are wide, so bulbs use every other column but every row.
func perimeter(w, h int) (at [][2]int) {
	for x := 0; x < w; x += 2 {
		at = append(at, [2]int{x, 0})
	}
	for y := 1; y < h-1; y++ {
		at = append(at, [2]int{w - 1, y})
	}
	for x := w - 1; x >= 0; x -= 2 {
		at = append(at, [2]int{x, h - 1})
	}
	for y := h - 2; y > 0; y-- {
		at = append(at, [2]int{0, y})
	}
	return at
}

// hue returns a fully saturated colour from the wheel; whole turns repeat.
func hue(turn float64) Color {
	channel := func(shift float64) float64 {
		t := turn + shift
		t -= math.Floor(t)
		return 255 * math.Max(0, math.Min(1, math.Abs(t*6-3)-1))
	}
	return Color{channel(0), channel(2.0 / 3), channel(1.0 / 3)}
}
