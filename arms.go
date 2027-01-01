package main

import "math"

type Item int

const (
	Clips Item = iota
	Rounds
	Grenades
	RifleItem
	PowerCell
)

// Gun is a kind of weapon. Magazines and spare rounds are kept in the Game.
type Gun struct {
	Name      string
	Clip      int
	MaxSpare  int
	Every     float64 // seconds between shots
	Reload    float64
	Damage    int
	Spread    float64 // radians
	Art       *Sprite
	BoxOf     int // rounds in a pickup
	Kick      float64
	HeardFrom int // cells
}

const (
	pistol = iota
	rifle
)

var guns = [...]*Gun{
	{Name: "PISTOL", Clip: clipSize, MaxSpare: maxSpare, Every: shotEvery, Reload: reloadTime, Damage: shotDamage,
		Art: gunArt, BoxOf: clipSize, Kick: 0.14, HeardFrom: 9},
	{Name: "RIFLE", Clip: 30, MaxSpare: 150, Every: 0.095, Reload: 1.3, Damage: 6, Spread: 0.045,
		Art: rifleArt, BoxOf: 30, Kick: 0.09, HeardFrom: 11},
}

func (g *Game) gun() *Gun { return guns[g.Weapon] }

type load struct{ Clip, Spare int }

// Switch swaps weapons, putting the rounds of the old one away.
func (g *Game) Switch(to int) {
	if to == g.Weapon || to == rifle && !g.HasRifle {
		return
	}
	now := load{g.Clip, g.Spare}
	g.Clip, g.Spare = g.away.Clip, g.away.Spare
	g.away, g.Weapon = now, to
	g.Reload, g.Cooldown = 0, 0.3
	if g.Clip == 0 {
		g.StartReload()
	}
}

// stow adds rounds for a gun, whichever is in hand. It reports whether any fitted.
func (g *Game) stow(gun, n int) bool {
	spare := &g.Spare
	if gun != g.Weapon {
		spare = &g.away.Spare
	}
	if *spare >= guns[gun].MaxSpare {
		return false
	}
	*spare = min(guns[gun].MaxSpare, *spare+n)
	if g.Clip == 0 {
		g.StartReload()
	}
	return true
}

// take picks something up, or reports that there is no room for it.
func (g *Game) take(it Item) bool {
	switch it {
	case PowerCell:
		g.Mission = ReturnCell
		g.say("Got the power cell. Back to MARROW", 3)
	case RifleItem:
		if g.HasRifle {
			g.Nades = min(maxNades, g.Nades+4)
			g.stow(rifle, 60)
			return true
		}
		g.HasRifle, g.Nades = true, g.Nades+4
		g.away = load{guns[rifle].Clip, 60}
		g.Switch(rifle)
		if touch {
			g.say("A rifle, with grenades!", 4)
		} else {
			g.say("A rifle! G: grenade   1, 2: switch guns", 5)
		}
	case Grenades:
		if g.Nades >= maxNades {
			return false
		}
		g.Nades = min(maxNades, g.Nades+3)
		g.say("Picked up grenades", 1.2)
	case Rounds:
		if !g.stow(rifle, guns[rifle].BoxOf) {
			return false
		}
		g.say("Picked up rifle rounds", 1.2)
	default:
		if !g.stow(pistol, guns[pistol].BoxOf) {
			return false
		}
		g.say("Picked up a clip", 1.2)
	}
	return true
}

const (
	maxNades    = 9
	nadeSpeed   = 7.0
	nadeFuse    = 1.4
	blastRadius = 2.0
	blastDamage = 70
	blastHurts  = 30 // at most, if it is you
	blastShows  = 0.35
)

type Nade struct {
	At, Vel vec
	Fuse    float64
}

type Blast struct {
	At  vec
	For float64
}

func (g *Game) Launch() {
	switch {
	case !g.HasRifle:
		g.say("Grenades need the rifle, on deck 5", 2)
		return
	case g.Cooldown > 0:
		return
	case g.Nades == 0:
		g.say("No grenades", 1)
		return
	}
	g.Switch(rifle)
	g.Nades--
	g.Reload, g.Cooldown, g.Kick, g.Flash = 0, 0.6, 0.2, 0.04
	fx, fy := g.facing()
	at := g.eye()
	at.z -= 0.08
	g.Lobbed = append(g.Lobbed, Nade{at, vec{fx * nadeSpeed, fy * nadeSpeed, 1.3}, nadeFuse})
}

// lob moves grenades, which bounce off the ship and burst on enemies.
func (g *Game) lob(dt float64) {
	keep := g.Lobbed[:0]
	for _, n := range g.Lobbed {
		n.Vel.z -= 6 * dt
		stops := func(x, y, z float64) bool {
			c := g.L.Over(x, y)
			return c.Solid || z < c.stand()-0.02 || z > c.Ceil
		}
		if stops(n.At.x+n.Vel.x*dt, n.At.y, n.At.z) {
			n.Vel.x *= -0.5
		}
		if stops(n.At.x, n.At.y+n.Vel.y*dt, n.At.z) {
			n.Vel.y *= -0.5
		}
		n.At.x, n.At.y = n.At.x+n.Vel.x*dt, n.At.y+n.Vel.y*dt
		n.At.z += n.Vel.z * dt
		c := g.L.Over(n.At.x, n.At.y)
		if low := c.stand() + 0.04; n.At.z < low {
			n.At.z, n.Vel = low, vec{n.Vel.x * 0.7, n.Vel.y * 0.7, math.Abs(n.Vel.z) * 0.45}
		} else if n.At.z > c.Ceil-0.04 {
			n.At.z, n.Vel.z = c.Ceil-0.04, 0
		}
		n.Fuse -= dt
		for _, e := range g.Enemies {
			if m := e.middle(); e.Dead == 0 && flat(m, n.At) < e.Wide/2+0.1 && math.Abs(m.z-n.At.z) < e.High*0.7 {
				n.Fuse = 0
			}
		}
		if n.Fuse > 0 {
			keep = append(keep, n)
			continue
		}
		g.blast(n.At)
	}
	g.Lobbed = keep
	blasts := g.Blasts[:0]
	for _, b := range g.Blasts {
		if b.For -= dt; b.For > 0 {
			blasts = append(blasts, b)
		}
	}
	g.Blasts = blasts
}

func (g *Game) blast(at vec) {
	at.z += 0.08
	g.Blasts = append(g.Blasts, Blast{at, blastShows})
	g.burst(at, 26, Color{255, 190, 90}, true)
	g.Kick = 0.25
	force := func(to vec) float64 {
		d := math.Hypot(flat(at, to), at.z-to.z)
		if d > blastRadius || !g.L.Clear(at, to) {
			return 0
		}
		return min(1, 1.25-d/blastRadius)
	}
	for _, e := range g.Enemies {
		if e.Dead > 0 {
			continue
		}
		if f := force(e.middle()); f > 0 {
			g.wound(e, int(blastDamage*f))
		}
		if n := g.walk(e.At); n >= 0 && n < 14 {
			e.Awake = true
		}
	}
	if f := force(g.eye()); f > 0 {
		g.hurt(blastHurts * f)
	}
}

const armourArc = 1.1 // radians either side of where it faces

// shielded reports whether a shot from here would land on armour.
func (g *Game) shielded(e *Enemy) bool {
	return e.Armoured && math.Abs(turnTo(e.Face, math.Atan2(g.At.y-e.At.y, g.At.x-e.At.x))) < armourArc
}

// turnTo is the shortest turn from one angle to another.
func turnTo(from, to float64) float64 { return math.Remainder(to-from, 2*math.Pi) }

// wardenTurn: slow to come round, and stuck facing one way while it aims.
func (g *Game) wardenTurn(e *Enemy, d float64, sees bool, dt float64) {
	off := turnTo(e.Face, math.Atan2(g.At.y-e.At.y, g.At.x-e.At.x))
	if e.Wind == 0 && sees {
		e.Face += max(-e.Turn*dt, min(e.Turn*dt, off))
	}
	if sees && (e.Wind > 0 || e.Rest == 0 && d < 10 && math.Abs(off) < 0.4) {
		if e.Wind += dt; e.Wind < e.Windup {
			return
		}
		e.Wind, e.Rest = 0, e.Rests
		if d < 1.15 && math.Abs(off) < 1 && math.Abs(e.At.z-g.At.z) < 0.5 {
			g.hurt(e.Damage)
			return
		}
		for _, a := range []float64{-0.16, 0, 0.16} {
			g.shootAt(e.middle(), a)
		}
		return
	}
	e.Wind = 0
	if d < 1.3 && sees {
		return
	}
	was := e.At
	g.chase(e, d, dt)
	if !sees && flat(was, e.At) > 0 {
		e.Face += turnTo(e.Face, math.Atan2(e.At.y-was.y, e.At.x-was.x)) * min(1, 4*dt)
	}
}

// Carry is what survives from deck to deck, and what a checkpoint keeps.
type Carry struct {
	Deck        int
	Weapon      int
	Clip, Spare int
	away        load
	HasRifle    bool
	Nades       int
	Kills       int
	Faced       int
	Read        int
	Woke        bool
}

func (g *Game) carry(deck int) *Carry {
	c := &Carry{deck, g.Weapon, g.Clip, g.Spare, g.away, g.HasRifle, g.Nades, g.Kills, g.Faced, g.Read, g.Woke}
	c.Clip = g.gun().Clip
	c.Spare = max(c.Spare, 3*g.gun().Clip) // never start a deck empty-handed
	if deck >= 2 && c.HasRifle {           // there is a lot to shoot down there
		rounds, clips := &c.Spare, &c.away.Spare
		if c.Weapon == pistol {
			rounds, clips = clips, rounds
		}
		*rounds, *clips = max(*rounds, 90), max(*clips, 24)
	}
	return c
}

// board starts a deck and makes it the checkpoint.
func (g *Game) board(c *Carry) {
	run, shots, hits, skipped := g.Run, g.Shots, g.Hits, g.skipped
	g.setUp(c.Deck)
	g.Run, g.Shots, g.Hits, g.skipped = run, shots, hits, skipped
	g.Weapon, g.Clip, g.Spare, g.away = c.Weapon, c.Clip, c.Spare, c.away
	g.HasRifle, g.Nades, g.Read, g.Woke = c.HasRifle, c.Nades, c.Read, c.Woke
	g.Kills, g.Faced = c.Kills, c.Faced+len(g.Enemies)
	g.saved = c
	g.Mode = Playing
	g.say(g.L.Deck.Hello, 4)
}

// logsAboard counts the crew logs on every deck.
func logsAboard() (n int) {
	for _, d := range decks {
		n += len(d.Logs)
	}
	return n
}
