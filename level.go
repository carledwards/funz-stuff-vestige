package main

import "math"

// The ship is a grid of cells, each with its own floor and ceiling height. One
// cell is about two metres; heights use the same unit.
var deck4 = []string{
	"################T###############",
	"############ppppppppp###########",
	"#aaaa#######2ppppppp2####eeeeee#",
	"#aaaa#######1hhhhhhh1####eeeeee#",
	"#aaaaDcccccDhhhhhhhhh####eeezze#",
	"#aaaa##ccc##hh#hhh#hhXxxxeeezze#",
	"############hhhhhhhhh####eeeeee#",
	"########kkkKhh#hhh#hhKkkk#######",
	"###########Shhhhhhhhh###########",
	"################M###############",
	"################c###############",
	"################4###############",
	"################5###############",
	"#########sssssssssssssss########",
	"#########ssbbssssssssbBsggggg###",
	"#########ssbBsssssssssssggggg###",
	"#########ssssssssBssssssggggg###",
	"########SsssssssssssssssLgggg###",
	"#########sssbssssssbbsssggggg###",
	"#########sssssssssssBsssggggg###",
	"############I###################",
}

type Tex int

const (
	texPanel Tex = iota
	texPipes
	texHold
	texCloset
	texBay
	texDoor
	texCrate
	texLift
	texTerminal
	texStation
	texLog
	texSwitch
	texReactor
	texCore
	texQuarters
	texConsole
	texIce
	texWindow
)

type Style struct {
	Floor, Ceil float64
	Wall        Tex   // what surrounds you when you stand here
	Riser       Tex   // what you see when this cell stands higher
	Light       Color // 1 is full brightness
	Flicker     bool
	Pad         bool // glowing floor
	Wet         bool // floods
}

var (
	hallLight = Color{0.72, 0.95, 1.05}
	holdLight = Color{0.95, 0.72, 0.5}
	styles    = map[byte]*Style{
		'a': {Floor: 0, Ceil: 1.05, Wall: texPanel, Light: Color{0.75, 0.85, 1.1}},
		'c': {Floor: 0, Ceil: 0.95, Wall: texPipes, Light: Color{0.95, 0.68, 0.45}, Flicker: true},
		'h': {Floor: 0, Ceil: 2, Wall: texPanel, Light: hallLight},
		'1': {Floor: 0.25, Ceil: 2, Wall: texPanel, Light: hallLight},
		'2': {Floor: 0.5, Ceil: 2, Wall: texPanel, Light: hallLight},
		'p': {Floor: 0.75, Ceil: 2, Wall: texPanel, Light: Color{0.85, 1.1, 1}},
		'4': {Floor: -0.25, Ceil: 0.9, Wall: texPipes, Light: Color{0.8, 0.55, 0.4}, Flicker: true},
		'5': {Floor: -0.5, Ceil: 0.9, Wall: texPipes, Light: Color{0.8, 0.55, 0.4}, Flicker: true},
		's': {Floor: -0.75, Ceil: 1.4, Wall: texHold, Light: holdLight},
		'b': {Floor: -0.3, Ceil: 1.4, Wall: texHold, Riser: texCrate, Light: holdLight},
		'B': {Floor: 0.15, Ceil: 1.4, Wall: texHold, Riser: texCrate, Light: holdLight},
		'g': {Floor: 0.5, Ceil: 1.4, Wall: texHold, Riser: texHold, Light: Color{1.05, 0.85, 0.55}},
		'L': {Floor: -0.75, Ceil: 1.4, Wall: texHold, Riser: texLift, Light: Color{1.1, 0.95, 0.5}},
		'k': {Floor: 0, Ceil: 0.95, Wall: texCloset, Light: Color{0.95, 0.22, 0.2}},
		'x': {Floor: 0, Ceil: 0.95, Wall: texBay, Light: Color{0.5, 0.95, 0.65}},
		'e': {Floor: 0, Ceil: 1.6, Wall: texBay, Light: Color{0.6, 1.05, 0.75}},
		'z': {Floor: 0, Ceil: 1.6, Wall: texBay, Light: Color{0.6, 1.05, 0.75}, Pad: true},
		'd': {Floor: 0, Ceil: 1.8, Wall: texPanel, Light: Color{0.36, 0.42, 0.62}},
		'o': {Floor: 0, Ceil: 1.5, Wall: texPipes, Light: Color{1, 0.55, 0.35}},
		'q': {Floor: 0, Ceil: 1, Wall: texQuarters, Light: Color{0.72, 0.62, 0.5}, Flicker: true},
		'6': {Floor: -0.3, Ceil: 1.6, Wall: texPanel, Light: Color{0.36, 0.55, 0.62}, Wet: true},
		'7': {Floor: -0.6, Ceil: 1.4, Wall: texPanel, Light: Color{0.36, 0.6, 0.62}, Wet: true},
		'8': {Floor: -0.9, Ceil: 1.2, Wall: texPanel, Light: Color{0.38, 0.65, 0.65}, Wet: true},
		'w': {Floor: -1.2, Ceil: 1, Wall: texPipes, Light: Color{0.4, 0.72, 0.7}, Wet: true},
		'u': {Floor: -1.2, Ceil: -0.3, Wall: texPipes, Light: Color{0.5, 0.45, 0.8}, Wet: true},
		'v': {Floor: -0.4, Ceil: 0.45, Wall: texPipes, Light: Color{0.45, 0.5, 0.4}},
		'n': {Floor: -0.2, Ceil: 0.65, Wall: texPipes, Light: Color{0.45, 0.5, 0.4}},
		'm': {Floor: -0.9, Ceil: 0.9, Wall: texCore, Light: Color{0.8, 0.6, 1.15}},
		'f': {Floor: 0, Ceil: 1.5, Wall: texIce, Light: Color{0.62, 0.85, 1.15}},
		'i': {Floor: 0.25, Ceil: 1.5, Wall: texIce, Riser: texIce, Light: Color{0.6, 0.85, 1.1}},
		'j': {Floor: 0.5, Ceil: 1.5, Wall: texIce, Riser: texIce, Light: Color{0.6, 0.9, 1.05}},
		't': {Floor: 0, Ceil: 1.2, Wall: texCore, Light: Color{1, 0.6, 1.3}}, // where the ship folds
		'y': {Floor: 0, Ceil: 2.4, Wall: texPanel, Light: Color{0.6, 0.62, 0.95}},
		'Y': {Floor: 0.3, Ceil: 2.4, Wall: texPanel, Riser: texCore, Light: Color{0.95, 0.6, 0.85}},
		'D': {Floor: 0, Ceil: doorHeight, Wall: texPanel, Light: Color{0.7, 0.7, 0.75}},
	}
)

const (
	doorHeight = 0.95
	doorSpeed  = 1.8 // of its height a second
	doorStays  = 3.5 // seconds
	liftLow    = -0.75
	liftHigh   = 0.5
	liftSpeed  = 0.6
	liftWaits  = 1.8
	maxStep    = 0.31 // steps are 0.3 at most
	airStep    = 0.08 // what you can still scrape over in mid-air
	maxLeap    = 0.95 // how far up a skitter springs
	headroom   = 0.6
	flooded    = -0.3  // where the water stands
	halfDry    = -0.45 // after one switch: the way through is still under
	dry        = -1.3
	drains     = 0.22 // a second
	wade       = 0.4  // you float this far under the surface
)

type Door struct {
	X, Y   int
	Open   float64 // 0 shut, 1 fully up
	Going  bool    // up
	Stays  bool    // never shuts again
	Locked bool
	For    float64 // until it shuts
}

type Cell struct {
	*Style
	Ch          byte
	Solid       bool
	Floor, Ceil float64
	Water       float64 // height of the surface, for wet cells
	On          bool    // a thrown switch
	Door        *Door
}

type Level struct {
	Deck   *Deck
	Thrown int // pump switches
	water  float64
	W, H   int
	Cells  []Cell
	Doors  []*Door
	lifts  []*Cell
	up     bool // which way the lift is going
	wait   float64
}

func NewLevel(d *Deck) *Level {
	l := &Level{Deck: d, W: len(d.Map[0]), H: len(d.Map), up: true, wait: liftWaits, water: flooded}
	for y, row := range d.Map {
		for x := range row {
			c := Cell{Ch: row[x], Water: flooded}
			key := c.Ch
			switch c.Ch {
			case 'D', 'A', 'M', 'X', 'K':
				c.Door = &Door{X: x, Y: y, Locked: c.Ch != 'D' && c.Ch != 'A'}
				l.Doors = append(l.Doors, c.Door)
				key = 'D'
			}
			if c.Style = styles[key]; c.Style == nil {
				c.Solid = true
			} else {
				c.Floor, c.Ceil = c.Style.Floor, c.Style.Ceil
			}
			if c.Door != nil {
				c.Ceil = c.Floor
			}
			l.Cells = append(l.Cells, c)
		}
	}
	for i := range l.Cells {
		if l.Cells[i].Ch == 'L' {
			l.lifts = append(l.lifts, &l.Cells[i])
		}
	}
	return l
}

// surface is what you see underfoot, and stand is where feet or a swimmer rest.
func (c *Cell) surface() float64 {
	if c.Style != nil && c.Wet {
		return max(c.Floor, min(c.Water, c.Ceil))
	}
	return c.Floor
}

func (c *Cell) stand() float64 {
	if c.Style != nil && c.Wet {
		return max(c.Floor, c.Water-wade)
	}
	return c.Floor
}

// Throw a pump switch. The last one empties the pump room.
func (l *Level) Throw(c *Cell) {
	c.On = true
	l.Thrown++
}

func (c *Cell) crate() bool { return c.Ch == 'b' || c.Ch == 'B' }

// Where finds a cell's place in the grid.
func (l *Level) Where(c *Cell) (x, y int) {
	for i := range l.Cells {
		if &l.Cells[i] == c {
			return i % l.W, i / l.W
		}
	}
	return -1, -1
}

// wrap brings a column back onto the map. On a deck that folds, its two sides
// are joined: what goes out on one comes in on the other.
func (l *Level) wrap(x int) int {
	if l.Deck.Folds {
		return ((x % l.W) + l.W) % l.W
	}
	return x
}

var outside = &Cell{Ch: '#', Solid: true}

func (l *Level) At(x, y int) *Cell {
	x = l.wrap(x)
	if x < 0 || y < 0 || x >= l.W || y >= l.H {
		return outside
	}
	return &l.Cells[y*l.W+x]
}

func (l *Level) Over(x, y float64) *Cell { return l.At(int(math.Floor(x)), int(math.Floor(y))) }

// Unlock opens every door of a kind for good.
func (l *Level) Unlock(ch byte) {
	for _, d := range l.Doors {
		if l.At(d.X, d.Y).Ch == ch {
			d.Locked, d.Going, d.Stays = false, true, true
		}
	}
}

func (d *Door) Push() { d.Going, d.For = true, doorStays }

// Tick moves doors and lifts. occupied reports whether someone is in a doorway.
func (l *Level) Tick(dt float64, occupied func(x, y int) bool) {
	for _, d := range l.Doors {
		if d.Going {
			d.Open = min(1, d.Open+doorSpeed*dt)
			if d.Open == 1 && !d.Stays {
				if d.For -= dt; d.For <= 0 {
					d.Going = false
				}
			}
		} else if d.Open > 0 {
			if occupied(d.X, d.Y) {
				d.Push()
			} else {
				d.Open = max(0, d.Open-doorSpeed*dt)
			}
		}
		c := l.At(d.X, d.Y)
		c.Ceil = c.Floor + d.Open*doorHeight
	}
	if goal := [...]float64{flooded, halfDry, dry}[l.Thrown]; l.water > goal {
		l.water = max(goal, l.water-drains*dt)
		for i := range l.Cells {
			l.Cells[i].Water = l.water
		}
	}
	if l.wait > 0 {
		l.wait -= dt
		return
	}
	for _, c := range l.lifts {
		if l.up {
			c.Floor = min(liftHigh, c.Floor+liftSpeed*dt)
		} else {
			c.Floor = max(liftLow, c.Floor-liftSpeed*dt)
		}
		if c.Floor == liftHigh || c.Floor == liftLow {
			l.up, l.wait = c.Floor == liftLow, liftWaits
		}
	}
}

// fits reports whether something at height z can move into a cell.
func (c *Cell) fits(z, step float64) bool {
	return !c.Solid && c.stand()-z <= step && c.Ceil-max(c.stand(), z) >= headroom
}

// Clear reports whether nothing solid lies between two points.
func (l *Level) Clear(a, b vec) bool {
	n := int(math.Hypot(b.x-a.x, b.y-a.y)/0.06) + 1
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		c := l.Over(a.x+(b.x-a.x)*t, a.y+(b.y-a.y)*t)
		if z := a.z + (b.z-a.z)*t; c.Solid || z < c.surface() || z > c.Ceil {
			return false
		}
	}
	return true
}

// Field measures the walk from every cell to one target, so that enemies can
// come around corners. -1 means there is no way there.
func (l *Level) Field(tx, ty int, throughLocked bool) []int {
	far := make([]int, len(l.Cells))
	for i := range far {
		far[i] = -1
	}
	target := l.At(tx, ty)
	if target.Solid {
		return far
	}
	far[ty*l.W+tx] = 0
	queue := [][2]int{{tx, ty}}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		to := l.At(at[0], at[1])
		for _, d := range around {
			x, y := l.wrap(at[0]+d[0]), at[1]+d[1]
			from := l.At(x, y)
			if from.Solid || far[y*l.W+x] >= 0 || from.Door != nil && from.Door.Locked && !throughLocked {
				continue
			}
			floor := func(c *Cell, other *Cell) float64 {
				if c.Ch == 'L' && throughLocked { // it will come
					return max(liftLow, min(liftHigh, other.Floor))
				}
				return c.stand()
			}
			if !throughLocked && to.Door == nil && to.Ceil-max(to.stand(), from.stand()) < headroom {
				continue
			}
			step := maxStep
			if to == target && to.crate() { // a skitter beside it can spring up
				step = maxLeap
			}
			if floor(to, from)-floor(from, to) > step {
				continue
			}
			far[y*l.W+x] = far[at[1]*l.W+at[0]] + 1
			queue = append(queue, [2]int{x, y})
		}
	}
	return far
}

var around = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
