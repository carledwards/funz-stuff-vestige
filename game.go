package main

import (
	"math"
	"math/rand"
)

const (
	walkSpeed = 2.7 // cells a second
	stepSpeed = 2.3 // sideways and backwards
	walkGrip  = 11.0
	jumpSpeed = 3.0 // enough to rise half a cell
	gravity   = 9.0
	jumpGrace = 0.12 // seconds early or late that a jump still counts
	turnSlow  = 1.1  // radians a second, as a turn begins
	turnFast  = 2.7
	turnRamp  = 0.22 // seconds from one to the other
	moveTap   = 0.28 // how long one press lasts where releases aren't reported
	turnTap   = 0.11

	eyeHeight  = 0.55
	bodyRadius = 0.22
	reach      = 1.1 // for using things

	clipSize     = 8
	maxSpare     = 64
	shotEvery    = 0.27
	reloadTime   = 0.9
	shotDamage   = 10
	punchDamage  = 14
	punchReach   = 1.0
	aimHelp      = 0.035 // radians either side
	aimHelpTouch = 0.08  // a thumb is less exact

	// The view tilts to what the sights are on. It changes nothing about the shot.
	tiltMost  = 0.35   // the steepest, as rise over distance
	tiltTo    = 6.0    // how quickly it gets there
	tiltBack  = 3.0    // and back to level
	tiltHold  = 0.4    // seconds it waits before levelling, so that it never bobs
	lookSpeed = 0.0024 // radians a pixel of mouse

	biteHeight = 0.36 // jump higher than this and teeth miss
	boltSpeed  = 4.6
	boltDamage = 8
	chargeRate = 40 // shield a second at a station
	overPause  = 0.7
	hitShows   = 0.13
)

type vec struct{ x, y, z float64 } // z is up

type Mode int

const (
	Title Mode = iota
	Playing
	Reading // at a terminal
	Dead
	Won
)

// Mission counts through what MARROW wants.
type Mission int

const (
	FindTerminal Mission = iota
	FetchCell
	ReturnCell
	Escape
	FindMarrow
	Pumps
	Core
	Nests
	Lift
	Bridge
	Fight
	Pod
)

var orders = [...]string{
	"Find a working terminal",
	"Get the power cell from the hold",
	"Take the power cell back to MARROW",
	"RUN! The shuttle bay is open",
	"Find MARROW on this deck",
	"Throw the two pump switches",
	"Go through the pump room to the core",
	"Destroy the nests",
	"Take the lift, north of the ridge",
	"Find the bridge",
	"Kill the shepherd",
	"Get to the escape pod, north",
}

type Kind struct {
	Name          string
	Art           *[2]*Sprite
	Life          int
	Speed         float64
	Wide, High    float64
	Hover         float64
	Ranged        bool
	Armoured      bool
	Nest          bool // stays put and hatches mites
	Boss          bool
	Turn          float64 // radians a second
	Damage        float64
	Windup, Rests float64
	Blood         Color
}

var (
	skitter = &Kind{Name: "skitter", Art: &skitterArt, Life: 20, Speed: 1.9, Wide: 0.62, High: 0.38,
		Damage: 6, Windup: 0.4, Rests: 0.7, Blood: Color{150, 210, 80}}
	lantern = &Kind{Name: "lantern", Art: &lanternArt, Life: 40, Speed: 0.9, Wide: 0.52, High: 0.62, Hover: 0.14,
		Ranged: true, Windup: 0.55, Rests: 1.5, Blood: Color{255, 180, 70}}
	warden = &Kind{Name: "warden", Art: &wardenArt, Life: 90, Speed: 0.85, Wide: 0.78, High: 0.86,
		Armoured: true, Turn: 0.95, Damage: 16, Windup: 0.8, Rests: 1.9, Blood: Color{255, 120, 60}}
	mite = &Kind{Name: "mite", Art: &miteArt, Life: 6, Speed: 2.3, Wide: 0.36, High: 0.2,
		Damage: 4, Windup: 0.35, Rests: 0.9, Blood: Color{150, 210, 80}}
	nest = &Kind{Name: "nest", Art: &nestArt, Life: 100, Wide: 0.95, High: 0.8,
		Nest: true, Windup: 1, Rests: 3, Blood: Color{200, 230, 90}}
	shepherd = &Kind{Name: "shepherd", Art: &shepherdArt, Life: 300, Speed: 0.8, Wide: 1.15, High: 1.3,
		Boss: true, Damage: 16, Windup: 0.9, Rests: 2, Blood: Color{220, 120, 255}}
)

type Enemy struct {
	*Kind
	At     vec
	Life   int
	Awake  bool
	Wind   float64 // builds up before an attack lands
	Rest   float64
	Hurt   float64
	Moved  float64 // how recently, for the motion sensor
	Walk   float64
	Side   float64 // which way it drifts
	Face   float64 // which way it looks
	Afloat float64
	Guards bool
	Called int     // times it has called for help
	Dead   float64 // seconds since
	Fall   float64
	Leap   vec // sideways speed while springing at you
}

type Pickup struct {
	At   vec
	Item Item
}

type Bolt struct{ At, Vel vec }

type Bit struct {
	At, Vel vec
	For     float64
	Col     Color
	Glow    bool
}

type Game struct {
	Mode    Mode
	Paused  bool
	Time    float64
	Ended   float64
	rng     *rand.Rand
	Deck    int
	first   int  // the deck to begin on
	skipped bool // so the time doesn't count
	saved   *Carry
	L       *Level
	At      vec // feet
	Vel     vec
	Angle   float64 // 0 faces east, turning right adds
	Fall    float64 // downward speed
	Ground  float64 // seconds since standing on something
	Leaping float64 // time left for a jump to happen
	Bob     float64
	turning float64

	Shield   float64
	Weapon   int
	Clip     int // in the gun you hold
	Spare    int
	away     load // the other gun's
	HasRifle bool
	Nades    int
	warned   bool
	Cooldown float64
	Reload   float64
	Flash    float64
	Kick     float64
	Tilt     float64 // how far up or down we are looking
	tiltFor  float64 // until it starts to level
	Punch    float64
	Struck   float64 // time left to show that a shot landed
	Felled   bool    // and that it was the last one needed
	Hurt     float64
	Charging bool

	Mission Mission
	Pages   [][]string
	Page    int
	PageFor float64
	then    func()
	Woke    bool // which ending

	Enemies []*Enemy
	Pickups []Pickup
	Bolts   []Bolt
	Lobbed  []Nade
	Blasts  []Blast
	Bits    []Bit

	Msg    string
	MsgFor float64

	Run, Best   float64 // seconds
	Record      bool
	Kills       int
	Faced       int // enemies met on every deck so far
	Read        int // logs
	Shots, Hits int

	field    []int
	fx, fy   int
	fieldFor float64
	held     [cmdCount]bool
	stickX   float64 // the phone's stick, -1 to 1
	stickY   float64
	tapped   [cmdCount]float64
}

func NewGame(seed int64) *Game {
	g := &Game{rng: rand.New(rand.NewSource(seed))}
	g.setUp(0)
	return g
}

func (g *Game) setUp(deck int) {
	d := decks[deck]
	*g = Game{rng: g.rng, Best: g.Best, Time: g.Time, Deck: deck, L: NewLevel(d), saved: g.saved, first: g.first,
		At: d.Start, Angle: d.Angle, Mission: d.Mission, Shield: 100, Clip: clipSize, Spare: 24}
	g.At.z = g.L.Over(g.At.x, g.At.y).stand()
	for _, c := range d.Cast {
		g.add(c.k, c.x, c.y)
	}
	for _, p := range d.Supplies {
		p.At.z = g.L.Over(p.At.x, p.At.y).stand()
		g.Pickups = append(g.Pickups, p)
	}
	g.fold()
}

// fold keeps everything on the side of you where you would meet it, on a deck
// whose two sides are joined. Nothing else needs to know that they are.
func (g *Game) fold() {
	if !g.L.Deck.Folds {
		return
	}
	w := float64(g.L.W)
	g.At.x -= math.Floor(g.At.x/w) * w
	near := func(p *vec) { p.x -= math.Round((p.x-g.At.x)/w) * w }
	for _, e := range g.Enemies {
		near(&e.At)
	}
	for i := range g.Pickups {
		near(&g.Pickups[i].At)
	}
	for i := range g.Bolts {
		near(&g.Bolts[i].At)
	}
	for i := range g.Lobbed {
		near(&g.Lobbed[i].At)
	}
	for i := range g.Blasts {
		near(&g.Blasts[i].At)
	}
	for i := range g.Bits {
		near(&g.Bits[i].At)
	}
}

func (g *Game) add(k *Kind, x, y float64) *Enemy {
	e := &Enemy{Kind: k, At: vec{x, y, g.L.Over(x, y).stand()}, Life: k.Life, Side: 1, Face: math.Pi / 2,
		Guards: g.L.Over(x, y).Ch == 'm' || k.Boss}
	if g.rng.Intn(2) == 0 {
		e.Side = -1
	}
	g.Enemies = append(g.Enemies, e)
	return e
}

// Start begins again from the last checkpoint, or from the beginning.
func (g *Game) Start() {
	if g.Mode == Dead && g.saved != nil {
		g.board(g.saved)
		return
	}
	g.setUp(g.first)
	g.skipped = g.first > 0
	if g.first > 1 {
		g.take(RifleItem) // you would have it by now
	}
	g.board(g.carry(g.first))
}

func (g *Game) say(s string, secs float64) { g.Msg, g.MsgFor = s, secs }

func (g *Game) ReleaseAll() {
	g.held, g.tapped = [cmdCount]bool{}, [cmdCount]float64{}
	g.stickX, g.stickY = 0, 0
}

// eased makes small pushes of the stick gentle and ignores the very smallest.
func eased(v, still float64) float64 {
	k := max(0, math.Abs(v)-still) / (1 - still)
	return math.Copysign(math.Pow(min(1, k), 1.6), v)
}

func (g *Game) on(c Cmd) float64 {
	if g.held[c] || g.tapped[c] > 0 {
		return 1
	}
	return 0
}

func (g *Game) facing() (x, y float64) { return math.Cos(g.Angle), math.Sin(g.Angle) }

func (g *Game) eye() vec { return vec{g.At.x, g.At.y, g.At.z + eyeHeight} }

func (g *Game) Tick(dt float64) {
	if g.Paused {
		return
	}
	g.Time += dt
	switch g.Mode {
	case Reading:
		g.PageFor += dt
		return
	case Playing:
	default:
		return
	}
	g.Run += dt
	g.steer(dt)
	g.L.Tick(dt, func(x, y int) bool {
		if overlaps(g.At, x, y) {
			return true
		}
		for _, e := range g.Enemies {
			at := e.At
			at.x += float64(g.L.wrap(int(math.Floor(at.x)))) - math.Floor(at.x) // back on the map
			if e.Dead == 0 && overlaps(at, x, y) {
				return true
			}
		}
		return false
	})
	g.land(dt)
	g.weapon(dt)
	g.think(dt)
	g.fly(dt)
	g.lob(dt)
	g.fold()
	g.tilt(dt)
	g.collect()
	if g.Charging {
		if !g.atStation() || g.Shield >= 100 {
			g.Charging = false
		} else if g.Shield = min(100, g.Shield+chargeRate*dt); g.Shield == 100 {
			g.say("Shield full", 1.5)
		}
	}
	for i := range g.tapped {
		g.tapped[i] = max(0, g.tapped[i]-dt)
	}
	for _, v := range []*float64{&g.Struck, &g.MsgFor, &g.Hurt, &g.Flash, &g.Kick, &g.Punch} {
		*v = max(0, *v-dt)
	}
	switch {
	case g.Shield <= 0:
		g.end(Dead)
	case g.L.Over(g.At.x, g.At.y).Pad:
		g.leave()
	}
}

// leave is what happens on a glowing floor: the next deck, or the end.
func (g *Game) leave() {
	next := func() { g.board(g.carry(g.Deck + 1)) }
	switch {
	case g.Deck == 0:
		g.show(returned, next)
	case g.Deck == 2 && g.Woke:
		g.show(risingAwake, next)
	case g.Deck == 2:
		g.show(rising, next)
	case g.Woke:
		g.show(awayAwake, func() { g.end(Won) })
	default:
		g.show(away, func() { g.end(Won) })
	}
}

func (g *Game) end(m Mode) {
	g.Mode, g.Ended = m, g.Time
	g.ReleaseAll()
	if m == Won {
		g.saved = nil
	}
	if m == Won && !g.skipped && (g.Best == 0 || g.Run < g.Best) {
		g.Record, g.Best = g.Best > 0, g.Run
	}
}

func (g *Game) steer(dt float64) {
	if turn := g.on(CmdRight) - g.on(CmdLeft); turn == 0 {
		g.turning = 0
	} else {
		g.turning = min(turnRamp, g.turning+dt)
		g.Angle += turn * (turnSlow + (turnFast-turnSlow)*g.turning/turnRamp) * dt
	}
	g.Angle += eased(g.stickX, 0.08) * turnFast * dt
	fx, fy := g.facing()
	ahead, side := g.on(CmdForward)-g.on(CmdBack)+min(1, eased(g.stickY, 0.2)*1.3), g.on(CmdStepRight)-g.on(CmdStepLeft)
	speed := walkSpeed
	if ahead <= 0 {
		speed = stepSpeed
	}
	if on := g.L.Over(g.At.x, g.At.y); on.surface()-on.Floor > 0.15 {
		speed *= 0.85 // wading
	}
	n := max(1, math.Hypot(ahead, side))
	ahead, side = ahead/n*speed, side/n*speed
	k := min(1, walkGrip*dt)
	g.Vel.x += (fx*ahead - fy*side - g.Vel.x) * k
	g.Vel.y += (fy*ahead + fx*side - g.Vel.y) * k
	was := g.At
	g.shove(&g.At, g.Vel.x*dt, g.Vel.y*dt, g.Fall, true)
	for _, e := range g.Enemies {
		if e.Dead == 0 {
			now, before := flat(e.At, g.At), flat(e.At, was)
			if now < 0.55 && now < before && math.Abs(e.At.z-g.At.z) < biteHeight {
				g.At.x, g.At.y = was.x, was.y
			}
		}
	}
	if g.Ground == 0 {
		g.Bob += flat(g.At, was) * 4.2
	}
}

func flat(a, b vec) float64 { return math.Hypot(a.x-b.x, a.y-b.y) }

// overlaps reports whether a body standing at p touches a cell.
func overlaps(p vec, x, y int) bool {
	return p.x+bodyRadius > float64(x) && p.x-bodyRadius < float64(x+1) &&
		p.y+bodyRadius > float64(y) && p.y-bodyRadius < float64(y+1)
}

// shove moves a body, sliding along whatever stops it and opening doors it
// walks into.
func (g *Game) shove(at *vec, dx, dy, fall float64, player bool) {
	step := maxStep
	if airborne(*at, fall, g.L.Over(at.x, at.y).stand()) {
		step = airStep
	}
	try := func(to vec) {
		z := max(at.z, g.L.Over(at.x, at.y).stand())
		for y := int(math.Floor(to.y - bodyRadius)); y <= int(math.Floor(to.y+bodyRadius)); y++ {
			for x := int(math.Floor(to.x - bodyRadius)); x <= int(math.Floor(to.x+bodyRadius)); x++ {
				c := g.L.At(x, y)
				if c.fits(z, step) {
					continue
				}
				// Just off a ledge, a body still touches the edge it left.
				inside := x == int(math.Floor(to.x)) && y == int(math.Floor(to.y))
				if !c.Solid && overlaps(*at, x, y) && !inside {
					continue
				}
				if d := c.Door; d != nil {
					if !d.Locked {
						d.Push()
					} else if player && g.MsgFor <= 0 {
						g.say("Locked", 1.2)
					}
				}
				return
			}
		}
		at.x, at.y = to.x, to.y
	}
	if dx != 0 {
		try(vec{at.x + dx, at.y, at.z})
	}
	if dy != 0 {
		try(vec{at.x, at.y + dy, at.z})
	}
}

func airborne(at vec, fall, floor float64) bool { return fall < 0 || at.z > floor+0.06 }

// settle eases a body up steps, drops it off ledges and brings jumps back down.
func settle(z *float64, fall *float64, on *Cell, dt float64) {
	floor := on.stand()
	if *z <= floor && *fall >= 0 {
		*z, *fall = min(floor, *z+max(2.6, (floor-*z)*14)*dt), 0
		return
	}
	*fall += gravity * dt
	*z -= *fall * dt
	if top := on.Ceil - headroom - 0.001; *z > top && *fall < 0 { // mind your head
		*z, *fall = max(floor, top), 0
	}
	if *z <= floor && *fall >= 0 {
		*z, *fall = floor, 0
	}
}

func (g *Game) land(dt float64) {
	on := g.L.Over(g.At.x, g.At.y)
	if g.Leaping > 0 && g.Ground < jumpGrace {
		g.Leaping, g.Ground, g.Fall = 0, jumpGrace, -jumpSpeed
	}
	g.Leaping = max(0, g.Leaping-dt)
	settle(&g.At.z, &g.Fall, on, dt)
	if airborne(g.At, g.Fall, on.stand()) {
		g.Ground += dt
	} else {
		g.Ground = 0
	}
}

// Jump leaves the ground now, or on landing if that is about to happen.
func (g *Game) Jump() { g.Leaping = jumpGrace }

// facingCell is the wall or door in front of you, within reach.
func (g *Game) facingCell() *Cell {
	fx, fy := g.facing()
	for t := 0.0; t < reach; t += 0.05 {
		if c := g.L.Over(g.At.x+fx*t, g.At.y+fy*t); c.Solid || c.Door != nil && c.Door.Open < 0.5 {
			return c
		}
	}
	return nil
}

func (g *Game) atStation() bool {
	c := g.facingCell()
	return c != nil && c.Ch == 'S'
}

// Prompt says what the use key would do here.
func (g *Game) Prompt() string {
	c := g.facingCell()
	switch {
	case c == nil:
	case c.Ch == 'T':
		return "E: talk to MARROW"
	case c.Ch == 'I':
		return "E: read the log"
	case c.Ch == 'V' && !c.On:
		return "E: throw the pump switch"
	case c.Ch == 'W' || c.Ch == 'Z':
		return "E: use this console"
	case c.Ch == 'S' && g.Charging:
		return "Recharging..."
	case c.Ch == 'S' && g.Shield < 100:
		return "E: recharge your shield"
	case c.Door != nil && !c.Door.Locked && !c.Door.Going:
		return "E: open"
	}
	return ""
}

func (g *Game) Use() {
	c := g.facingCell()
	switch {
	case c == nil:
	case c.Ch == 'T':
		g.read()
	case c.Ch == 'I':
		g.readLog(c)
	case c.Ch == 'V':
		g.throwSwitch(c)
	case c.Ch == 'W' || c.Ch == 'Z':
		g.finish(c.Ch == 'W')
	case c.Ch == 'S':
		if g.Shield >= 100 {
			g.say("Shield full", 1.5)
		} else {
			g.Charging = true
		}
	case c.Door != nil && c.Door.Locked:
		g.say("Locked", 1.2)
	case c.Door != nil:
		c.Door.Push()
	}
}

func (g *Game) read() {
	if g.Deck >= 2 {
		g.show(aboard(g.Deck, g.Mission, g.Woke), nil)
		return
	}
	switch g.Mission {
	case FindTerminal:
		g.show(hello, func() {
			g.Mission = FetchCell
			g.L.Unlock('M')
			g.say("The south door is open", 3)
		})
	case FetchCell:
		g.show(waiting, nil)
	case ReturnCell:
		g.show(thanks, func() {
			g.Mission = Escape
			g.L.Unlock('X')
			g.L.Unlock('K')
			for _, e := range g.Enemies {
				if g.L.Over(e.At.x, e.At.y).Ch == 'k' {
					e.Awake = true
				}
			}
			g.say("Every door on the deck just opened", 3)
		})
	case Escape:
		g.show(goodbye, nil)
	case FindMarrow:
		g.show(pumps, func() { g.Mission = Pumps })
	case Pumps:
		g.show(pumping, nil)
	default:
		g.show(drained, nil)
	}
}

// show puts pages on the screen, then does something once they are read.
func (g *Game) show(pages [][]string, then func()) {
	g.Pages, g.then = pages, then
	g.Mode, g.Page, g.PageFor = Reading, 0, 0
	g.ReleaseAll()
	g.Vel = vec{}
}

func (g *Game) readLog(c *Cell) {
	if !c.On {
		c.On = true
		g.Read++
	}
	x, y := g.L.Where(c)
	g.show(g.L.Deck.Logs[[2]int{x, y}], nil)
}

// throwSwitch drains some of the water, and the noise brings company.
func (g *Game) throwSwitch(c *Cell) {
	if c.On {
		g.say("It is already on", 1.2)
		return
	}
	g.L.Throw(c)
	for i := range g.L.Cells {
		if n := &g.L.Cells[i]; n.Ch == 'n' { // out of the vents
			x, y := g.L.Where(n)
			g.add(skitter, float64(x)+0.5, float64(y)+0.5).Awake = true
			g.Faced++
		}
	}
	if g.L.Thrown == 2 {
		g.Mission = Core
		g.say("The pump room is draining", 4)
		return
	}
	g.say("One pump running. Something heard it", 4)
}

// finish is the choice in the core. What comes after remembers it.
func (g *Game) finish(woke bool) {
	g.Woke = woke
	pages := sleep
	if woke {
		pages = wake
	}
	g.show(pages, func() { g.board(g.carry(g.Deck + 1)) })
}

// typed is how much of the page has appeared.
const typeRate = 90 // letters a second

func (g *Game) typed() (shown, all int) {
	for _, l := range g.Pages[g.Page] {
		all += len(l)
	}
	return min(all, int(g.PageFor*typeRate)), all
}

// Next finishes the page, turns it, or steps away from the terminal.
func (g *Game) Next() {
	if shown, all := g.typed(); shown < all {
		g.PageFor = 1e6
		return
	}
	if g.Page++; g.Page < len(g.Pages) {
		g.PageFor = 0
		return
	}
	g.Mode, g.Page = Playing, 0
	if then := g.then; then != nil {
		g.then = nil
		then()
	}
}

func (g *Game) weapon(dt float64) {
	g.Cooldown = max(0, g.Cooldown-dt)
	if g.Reload > 0 {
		if g.Reload -= dt; g.Reload <= 0 {
			n := min(g.gun().Clip-g.Clip, g.Spare)
			g.Clip, g.Spare, g.Reload = g.Clip+n, g.Spare-n, 0
		}
		return
	}
	if g.held[CmdFire] {
		g.Fire()
	}
}

func (g *Game) StartReload() {
	if g.Reload <= 0 && g.Clip < g.gun().Clip && g.Spare > 0 {
		g.Reload = g.gun().Reload
	}
}

// tilt looks up or down at whatever a shot would hit, and levels off after.
func (g *Game) tilt(dt float64) {
	want, rate := 0.0, tiltBack
	if e := g.inSights(30); e != nil {
		eye, at := g.eye(), e.middle()
		want, rate = (at.z-eye.z)/max(0.5, flat(at, eye)), tiltTo
		want = max(-tiltMost, min(tiltMost, want))
		g.tiltFor = tiltHold
	} else if g.tiltFor > 0 {
		g.tiltFor -= dt
		return
	}
	g.Tilt += (want - g.Tilt) * min(1, rate*dt)
}

// inSights finds the nearest enemy you are pointing at. Height looks after itself.
func (g *Game) inSights(within float64) (best *Enemy) {
	fx, fy := g.facing()
	near, help := within, aimHelp
	if touch {
		help = aimHelpTouch
	}
	for _, e := range g.Enemies {
		d := flat(e.At, g.At)
		if e.Dead > 0 || d > near {
			continue
		}
		dx, dy := e.At.x-g.At.x, e.At.y-g.At.y
		off := math.Abs(math.Atan2(fx*dy-fy*dx, fx*dx+fy*dy))
		if off < math.Atan2(e.Wide/2, d)+help && g.L.Clear(g.eye(), e.middle()) {
			best, near = e, d
		}
	}
	return best
}

func (e *Enemy) middle() vec {
	return vec{e.At.x, e.At.y, e.At.z + e.Afloat + e.Hover + e.High*0.6}
}

// afloat is how far to lift something so that water never hides it.
func afloat(at vec, on *Cell, sinks float64) float64 {
	if on.surface() == on.Floor {
		return 0
	}
	return max(0, on.surface()-sinks-at.z)
}

func (g *Game) Fire() {
	if g.Cooldown > 0 || g.Reload > 0 {
		return
	}
	if g.Clip == 0 {
		if g.Spare > 0 {
			g.StartReload()
			return
		}
		g.Cooldown, g.Punch = 0.45, 0.25
		if e := g.inSights(punchReach); e != nil {
			g.hit(e, punchDamage)
		}
		return
	}
	g.Clip--
	g.Shots++
	gun := g.gun()
	g.Cooldown, g.Flash, g.Kick = gun.Every, 0.06, gun.Kick
	aim := g.Angle
	g.Angle += (g.rng.Float64()*2 - 1) * gun.Spread // each round strays a little
	defer func() { g.Angle = aim }()
	for _, e := range g.Enemies { // they hear it, unless a locked door is in the way
		if n := g.walk(e.At); n >= 0 && n < gun.HeardFrom {
			e.Awake = true
		}
	}
	if e := g.inSights(30); e != nil {
		g.Hits++
		g.hit(e, gun.Damage)
	} else {
		fx, fy := g.facing()
		p := g.eye()
		for t := 0.0; t < 25; t += 0.05 {
			q := vec{p.x + fx*t, p.y + fy*t, p.z}
			if c := g.L.Over(q.x, q.y); c.Solid || q.z < c.surface() || q.z > c.Ceil {
				q.x, q.y = q.x-fx*0.06, q.y-fy*0.06
				g.burst(q, 5, Color{255, 220, 140}, true)
				break
			}
		}
	}
	if g.Clip == 0 {
		g.StartReload()
		if g.Spare == 0 {
			other := pistol + rifle - g.Weapon
			if g.away.Clip+g.away.Spare > 0 && (other == pistol || g.HasRifle) {
				g.Switch(other)
			} else {
				g.say("Out of ammunition. Use your fists", 2)
			}
		}
	}
}

func (g *Game) hit(e *Enemy, damage int) {
	if g.shielded(e) {
		damage = max(1, damage/5)
		at := e.middle()
		at.x, at.y = at.x+math.Cos(e.Face)*0.3, at.y+math.Sin(e.Face)*0.3
		g.burst(at, 3, Color{220, 230, 255}, true)
		if !g.warned {
			g.warned = true
			g.say("Armoured in front. Get behind it, or use grenades", 4)
		}
	}
	g.wound(e, damage)
}

func (g *Game) wound(e *Enemy, damage int) {
	e.Life -= damage
	e.Awake, e.Hurt = true, 0.16
	if e.Boss && e.Guards {
		g.meet(e)
	}
	g.Struck, g.Felled = hitShows, false
	g.burst(e.middle(), 9, e.Blood, true)
	if e.Life > 0 {
		return
	}
	e.Dead = 1e-6
	g.Kills++
	g.Struck, g.Felled = 2*hitShows, true
	g.burst(e.middle(), 18, e.Blood, true)
	switch {
	case e.Nest:
		g.Pickups = append(g.Pickups, Pickup{At: e.At, Item: Grenades})
		g.nestGone()
	case e.Boss:
		g.shepherdGone()
	case e.Kind == mite:
		if g.rng.Intn(5) == 0 || g.short() {
			g.Pickups = append(g.Pickups, Pickup{At: e.At, Item: Clips + Item(g.rng.Intn(2))})
		}
	case e.Armoured:
		g.Pickups = append(g.Pickups, Pickup{At: e.At, Item: Rounds})
	case e.Ranged && g.HasRifle && g.rng.Intn(2) == 0:
		g.Pickups = append(g.Pickups, Pickup{At: e.At, Item: Rounds})
	case e.Ranged:
		g.Pickups = append(g.Pickups, Pickup{At: e.At})
	case g.short():
		g.Pickups = append(g.Pickups, Pickup{At: e.At, Item: Rounds})
	}
}

// short of rounds: everything you kill then leaves some behind.
func (g *Game) short() bool {
	return g.HasRifle && g.Clip+g.Spare+g.away.Clip+g.away.Spare < 40
}

func (g *Game) burst(at vec, n int, c Color, glow bool) {
	for i := 0; i < n; i++ {
		v := vec{g.rng.NormFloat64() * 0.7, g.rng.NormFloat64() * 0.7, g.rng.Float64() * 2}
		g.Bits = append(g.Bits, Bit{at, v, 0.3 + g.rng.Float64()*0.4, c, glow})
	}
}

// walk is how many cells away something is on foot, or -1.
func (g *Game) walk(p vec) int {
	x, y := int(g.At.x), int(g.At.y)
	if g.field == nil || x != g.fx || y != g.fy || g.fieldFor <= 0 {
		g.field, g.fx, g.fy, g.fieldFor = g.L.Field(x, y, false), x, y, 0.3
	}
	return g.field[int(p.y)*g.L.W+g.L.wrap(int(math.Floor(p.x)))]
}

func (g *Game) hurt(damage float64) {
	g.Shield -= damage
	g.Hurt = 0.35
	g.Charging = false
}

func (g *Game) think(dt float64) {
	g.fieldFor -= dt
	for _, e := range g.Enemies {
		sinks := e.High * 0.25 // the rest of it shows
		if e.Ranged {
			sinks = 0
		}
		e.Afloat = afloat(e.At, g.L.Over(e.At.x, e.At.y), sinks)
		if e.Dead > 0 {
			e.Dead += dt
			continue
		}
		e.Rest, e.Hurt, e.Moved = max(0, e.Rest-dt), max(0, e.Hurt-dt), max(0, e.Moved-dt)
		settle(&e.At.z, &e.Fall, g.L.Over(e.At.x, e.At.y), dt)
		d := flat(e.At, g.At)
		sees := d < 13 && g.L.Clear(e.middle(), g.eye())
		if e.Boss && e.Guards {
			if here := g.L.Over(g.At.x, g.At.y).Ch; here == 'y' || here == 'Y' {
				g.meet(e)
			}
			continue
		}
		if !e.Awake {
			if sees && d < 8 {
				e.Awake, e.Rest = true, 0.5+g.rng.Float64()*0.4
			}
			continue
		}
		if here := g.L.Over(g.At.x, g.At.y).Ch; e.Guards && here != 'm' && here != 'u' {
			e.Wind = 0 // it stays in the core until you come to it
			continue
		}
		if e.Nest {
			g.hatch(e, dt)
			continue
		}
		if e.Boss {
			g.shepherdTurn(e, d, sees, dt)
			continue
		}
		if e.Ranged {
			g.lanternTurn(e, d, sees, dt)
			continue
		}
		if e.Armoured {
			g.wardenTurn(e, d, sees, dt)
			continue
		}
		if e.Leap != (vec{}) {
			g.spring(e, d, dt)
			continue
		}
		// Up on a crate you are out of reach, but not for long.
		if up := g.At.z - e.At.z; up >= biteHeight && up < maxLeap && d < 1.8 && g.Ground == 0 &&
			g.L.Clear(vec{e.At.x, e.At.y, g.At.z + 0.2}, g.eye()) {
			if e.Rest == 0 {
				if e.Wind += dt; e.Wind >= e.Windup {
					e.Fall = -math.Sqrt(2 * gravity * (up + 0.2))
					air := -e.Fall / gravity * 1.5
					e.Leap = vec{(g.At.x - e.At.x) / air, (g.At.y - e.At.y) / air, 1}
					e.Wind, e.Rest = 0, e.Rests*1.6
				}
			}
			continue
		}
		if d < 0.8 && math.Abs(e.At.z-g.At.z) < biteHeight {
			if e.Rest == 0 {
				if e.Wind += dt; e.Wind >= e.Windup {
					e.Wind, e.Rest = 0, e.Rests
					g.hurt(e.Damage)
				}
			}
			continue
		}
		e.Wind = 0
		g.chase(e, d, dt)
	}
}

// spring carries a leaping skitter through the air. Its bite counts once.
func (g *Game) spring(e *Enemy, d, dt float64) {
	g.shove(&e.At, e.Leap.x*dt, e.Leap.y*dt, e.Fall, false)
	e.Moved = 0.5
	if e.Leap.z > 0 && d < 0.6 && math.Abs(e.At.z-g.At.z) < biteHeight {
		e.Leap.z = 0
		g.hurt(e.Damage)
	}
	if e.Leap.z == 0 {
		e.Leap.x, e.Leap.y = e.Leap.x*0.9, e.Leap.y*0.9
	}
	if !airborne(e.At, e.Fall, g.L.Over(e.At.x, e.At.y).stand()) {
		e.Leap = vec{}
	}
}

// shootAt throws a bolt at the player, turned a little to one side.
func (g *Game) shootAt(from vec, aside float64) {
	to := g.eye()
	to.z -= 0.12
	x, y, z := to.x-from.x, to.y-from.y, to.z-from.z
	sin, cos := math.Sincos(aside)
	x, y = x*cos-y*sin, x*sin+y*cos
	k := boltSpeed / max(0.01, math.Sqrt(x*x+y*y+z*z))
	g.Bolts = append(g.Bolts, Bolt{from, vec{x * k, y * k, z * k}})
}

func (g *Game) lanternTurn(e *Enemy, d float64, sees bool, dt float64) {
	if sees && (e.Wind > 0 || e.Rest == 0 && d < 10) {
		if e.Wind += dt; e.Wind >= e.Windup {
			e.Wind, e.Rest = 0, e.Rests+g.rng.Float64()*0.8
			g.shootAt(e.middle(), 0)
		}
		return
	}
	e.Wind = 0
	if !sees || d > 6 {
		g.chase(e, d, dt)
		return
	}
	// In the open it circles, and turns back at anything in its way.
	was := e.At
	x, y := (g.At.x-e.At.x)/d, (g.At.y-e.At.y)/d
	back := 0.0
	if d < 2.5 {
		back = -0.8
	}
	g.wander(e, -y*e.Side+x*back, x*e.Side+y*back, dt)
	if flat(was, e.At) < e.Speed*dt*0.3 || g.rng.Float64() < dt*0.3 {
		e.Side = -e.Side
	}
}

// chase follows the shortest way to the player.
func (g *Game) chase(e *Enemy, d, dt float64) {
	tx, ty := g.At.x, g.At.y
	if n := g.walk(e.At); n > 1 {
		cx, cy := int(math.Floor(e.At.x)), int(e.At.y)
		for _, a := range around {
			x, y := cx+a[0], cy+a[1]
			if m := g.field[y*g.L.W+g.L.wrap(x)]; m >= 0 && m < n && g.L.At(x, y).stand()-g.L.At(cx, cy).stand() <= maxStep {
				tx, ty, n = float64(x)+0.5, float64(y)+0.5, m
			}
		}
	} else if n < 0 {
		return
	}
	x, y := tx-e.At.x, ty-e.At.y
	n := max(0.01, math.Hypot(x, y))
	g.wander(e, x/n, y/n, dt)
}

// wander takes one step, keeping apart from the others.
func (g *Game) wander(e *Enemy, x, y, dt float64) {
	for _, o := range g.Enemies {
		if d := flat(o.At, e.At); o != e && o.Dead == 0 && d < 0.6 && d > 0 {
			x += (e.At.x - o.At.x) / d * 0.8
			y += (e.At.y - o.At.y) / d * 0.8
		}
	}
	was, speed := e.At, e.Speed
	if on := g.L.Over(e.At.x, e.At.y); e.Hover == 0 && on.surface()-on.Floor > 0.15 {
		speed *= 0.6 // harder for them than for you
	}
	g.shove(&e.At, x*speed*dt, y*speed*dt, e.Fall, false)
	if step := flat(was, e.At); step > 0 {
		e.Walk += step
		e.Moved = 0.5
	}
}

func (g *Game) fly(dt float64) {
	keep := g.Bolts[:0]
	for _, b := range g.Bolts {
		b.At = vec{b.At.x + b.Vel.x*dt, b.At.y + b.Vel.y*dt, b.At.z + b.Vel.z*dt}
		c := g.L.Over(b.At.x, b.At.y)
		switch {
		case flat(b.At, g.At) < 0.3 && b.At.z > g.At.z && b.At.z < g.At.z+0.75:
			g.hurt(boltDamage)
		case c.Solid || b.At.z < c.surface() || b.At.z > c.Ceil:
			b.At.x, b.At.y = b.At.x-b.Vel.x*dt*2, b.At.y-b.Vel.y*dt*2
			g.burst(b.At, 6, Color{255, 170, 60}, true)
		default:
			keep = append(keep, b)
		}
	}
	g.Bolts = keep
	bits := g.Bits[:0]
	for _, b := range g.Bits {
		b.Vel.z -= 6 * dt
		b.At = vec{b.At.x + b.Vel.x*dt, b.At.y + b.Vel.y*dt, b.At.z + b.Vel.z*dt}
		if b.For -= dt; b.For > 0 {
			b.At.z = max(b.At.z, g.L.Over(b.At.x, b.At.y).surface()+0.01)
			bits = append(bits, b)
		}
	}
	g.Bits = bits
}

func (g *Game) collect() {
	keep := g.Pickups[:0]
	for _, p := range g.Pickups {
		p.At.z = g.L.Over(p.At.x, p.At.y).stand() // some of it floats
		if flat(p.At, g.At) < 0.5 && math.Abs(p.At.z-g.At.z) < 0.5 && g.take(p.Item) {
			continue
		}
		keep = append(keep, p)
	}
	g.Pickups = keep
}
