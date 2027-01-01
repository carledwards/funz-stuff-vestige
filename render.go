package main

import (
	"math"
	"sort"
)

type Color struct{ R, G, B float64 }

func (c Color) mul(k float64) Color { return Color{c.R * k, c.G * k, c.B * k} }
func (c Color) tint(d Color) Color  { return Color{c.R * d.R, c.G * d.G, c.B * d.B} }
func (c Color) add(d Color) Color   { return Color{c.R + d.R, c.G + d.G, c.B + d.B} }
func (c Color) mix(d Color, k float64) Color {
	return Color{c.R + (d.R-c.R)*k, c.G + (d.G-c.G)*k, c.B + (d.B-c.B)*k}
}

var (
	colWhite = Color{255, 255, 255}
	colGold  = Color{255, 208, 72}
	colRed   = Color{255, 72, 60}
	colGreen = Color{90, 240, 130}
	colDark  = Color{6, 8, 14} // what the distance fades to
)

type Canvas struct {
	W, H  int
	Pix   []Color
	depth []float64
	focal float64
	mid   float64 // the horizon
	sight float64 // the row the gun points at
	at    vec     // the camera
	fx    float64
	fy    float64
	flash float64
	time  float64
}

func (cv *Canvas) Resize(w, h int) {
	if w == cv.W && h == cv.H {
		return
	}
	cv.W, cv.H = w, h
	cv.Pix, cv.depth = make([]Color, w*h), make([]float64, w*h)
	cv.focal = min(0.66*float64(w), 1.25*float64(h))
}

func (cv *Canvas) Draw(g *Game) {
	cv.at = g.eye()
	cv.at.z += math.Sin(g.Bob) * 0.018
	cv.sight = float64(cv.H)*0.48 + g.Kick*12
	cv.mid = cv.sight + g.Tilt*cv.focal
	cv.fx, cv.fy = g.facing()
	if g.Mode == Title {
		cv.mid = cv.sight
		// drift around the hall
		a := g.Time * 0.12
		cv.at = vec{16.5 + math.Cos(a)*0.9, 6.4 + math.Sin(a)*1.2, 0.8}
		cv.fx, cv.fy = math.Cos(a*1.3+2), math.Sin(a*1.3+2)
	}
	cv.flash = min(1, g.Flash/0.05)
	for _, b := range g.Blasts {
		cv.flash = max(cv.flash, 1.6*b.For/blastShows)
	}
	cv.time = g.Time
	for x := 0; x < cv.W; x++ {
		cv.column(g.L, x)
	}
	cv.sprites(g)
	if g.Mode == Title {
		return
	}
	cv.weapon(g)
	cv.sensor(g)
	if g.Mode == Playing {
		cx, cy := cv.W/2, int(cv.sight)
		sight := Color{160, 255, 200}
		if e := g.inSights(30); e != nil {
			sight = colRed
			if g.shielded(e) {
				sight = Color{150, 160, 190} // it will only spark
			}
		}
		for _, d := range [][2]int{{-3, 0}, {-2, 0}, {3, 0}, {2, 0}, {0, -2}, {0, 2}} {
			i := (cy+d[1])*cv.W + cx + d[0]
			cv.Pix[i] = cv.Pix[i].mix(sight, 0.7)
		}
		if g.Struck > 0 { // an X round the sights says the shot landed
			c, reach := colWhite, 3
			if g.Felled {
				c, reach = colGold, 4
			}
			for n := 2; n <= reach; n++ {
				for _, d := range [][2]int{{n, n}, {-n, n}, {n, -n}, {-n, -n}} {
					cv.Pix[(cy+d[1])*cv.W+cx+d[0]] = c
				}
			}
		}
	}
	red := g.Hurt / 0.35 * 0.55
	if g.Mode == Dead {
		red = 0.6
	}
	if red > 0 {
		for y := 0; y < cv.H; y++ {
			for x := 0; x < cv.W; x++ {
				edge := math.Hypot(float64(x)/float64(cv.W)-0.5, float64(y)/float64(cv.H)-0.5) * 1.4
				i := y*cv.W + x
				cv.Pix[i] = cv.Pix[i].mix(Color{190, 20, 10}, red*min(1, 0.25+edge))
			}
		}
	}
}

// column walks one ray through the grid from near to far, filling the screen
// from the bottom and top towards the middle until nothing is left to see.
func (cv *Canvas) column(l *Level, px int) {
	k := (float64(px) + 0.5 - float64(cv.W)/2) / cv.focal
	dx, dy := cv.fx-cv.fy*k, cv.fy+cv.fx*k // one unit of depth
	x, y := int(math.Floor(cv.at.x)), int(math.Floor(cv.at.y))
	stepX, stepY := 1, 1
	nextX, nextY := math.Inf(1), math.Inf(1)
	perX, perY := math.Inf(1), math.Inf(1)
	if dx != 0 {
		perX = math.Abs(1 / dx)
		nextX = (float64(x+1) - cv.at.x) * perX
		if dx < 0 {
			stepX, nextX = -1, (cv.at.x-float64(x))*perX
		}
	}
	if dy != 0 {
		perY = math.Abs(1 / dy)
		nextY = (float64(y+1) - cv.at.y) * perY
		if dy < 0 {
			stepY, nextY = -1, (cv.at.y-float64(y))*perY
		}
	}
	top, bottom := 0, cv.H-1 // still empty, inclusive
	cur, near := l.At(x, y), 0.001
	put := func(py int, c Color, glow float64, lit *Cell, t, side float64) {
		i := py*cv.W + px
		cv.depth[i] = t
		cv.Pix[i] = cv.shade(c, glow, lit, t, side)
	}
	row := func(z, t float64) float64 { return cv.mid - (z-cv.at.z)*cv.focal/t }

	for top <= bottom {
		cx, cy := x, y
		sideX := nextX < nextY
		var far, u float64
		if sideX {
			far, x, nextX = nextX, x+stepX, nextX+perX
			u = cv.at.y + dy*far
		} else {
			far, y, nextY = nextY, y+stepY, nextY+perY
			u = cv.at.x + dx*far
		}
		far = max(far, 0.001)
		if far > 50 { // a folded deck can go on for ever
			for ; top <= bottom; top++ {
				cv.depth[top*cv.W+px], cv.Pix[top*cv.W+px] = far, colDark
			}
			return
		}
		u -= math.Floor(u)
		// The floor and ceiling of the cell we are crossing.
		if ground := cur.surface(); cv.at.z > ground {
			for ; bottom >= top && float64(bottom)+0.5 > row(ground, far); bottom-- {
				t := min(far, max(near, (cv.at.z-ground)*cv.focal/(float64(bottom)+0.5-cv.mid)))
				c, glow := floorTex(cur, cx, cy, cv.at.x+dx*t, cv.at.y+dy*t, t, cv.time)
				put(bottom, c, glow, cur, t, 0.85)
			}
		}
		if cv.at.z < cur.Ceil {
			for ; top <= bottom && float64(top)+0.5 < row(cur.Ceil, far); top++ {
				t := min(far, max(near, (cur.Ceil-cv.at.z)*cv.focal/(cv.mid-float64(top)-0.5)))
				c, glow := ceilTex(cur, cv.at.x+dx*t, cv.at.y+dy*t, t)
				put(top, c, glow, cur, t, 0.7)
			}
		}
		next := l.At(x, y)
		side := 1.0
		if !sideX {
			side = 0.74
		}
		wall := func(py int, tex Tex) {
			z := cv.at.z + (cv.mid-float64(py)-0.5)*far/cv.focal
			c, glow := wallTex(tex, u, z-cur.Floor, z, next, far, cv.time)
			put(py, c, glow, cur, far, side)
		}
		if next.Solid {
			tex := texPanel
			if cur.Style != nil {
				tex = cur.Wall
			}
			switch next.Ch {
			case 'T':
				tex = texTerminal
			case 'S':
				tex = texStation
			case 'I':
				tex = texLog
			case 'V':
				tex = texSwitch
			case 'R':
				tex = texReactor
			case 'W', 'Z':
				tex = texConsole
			case 'O':
				tex = texWindow
			}
			for ; top <= bottom; top++ {
				wall(top, tex)
			}
			return
		}
		if ground := next.surface(); ground > cur.surface() {
			for ; bottom >= top && float64(bottom)+0.5 > row(ground, far); bottom-- {
				wall(bottom, next.Riser)
			}
		}
		if next.Ceil < cur.Ceil {
			for ; top <= bottom && float64(top)+0.5 < row(next.Ceil, far); top++ {
				tex := cur.Wall
				if next.Door != nil && cv.at.z+(cv.mid-float64(top)-0.5)*far/cv.focal < next.Floor+doorHeight {
					tex = texDoor
				}
				wall(top, tex)
			}
		}
		cur, near = next, far
	}
}

// shade lights a surface by its room, the distance and the muzzle flash.
func (cv *Canvas) shade(c Color, glow float64, in *Cell, t, side float64) Color {
	light := Color{0.6, 0.6, 0.7}
	if in.Style != nil {
		light = in.Light
		if in.Flicker && math.Sin(cv.time*23)+math.Sin(cv.time*7.3)+math.Sin(cv.time*2.1) > 2.1 {
			light = light.mul(0.45)
		}
	}
	fade := 1 / (1 + 0.05*t + 0.022*t*t)
	lit := c.tint(light).mul(side * fade * 1.15)
	if cv.flash > 0 {
		lit = lit.add(c.tint(Color{1, 0.8, 0.45}).mul(cv.flash * 0.8 / (1 + t*t*0.35)))
	}
	if glow > 0 {
		lit = lit.mix(c.mul(0.35+0.65/(1+0.004*t*t)), glow)
	}
	return Color{min(255, lit.R+colDark.R), min(255, lit.G+colDark.G), min(255, lit.B+colDark.B)}
}

// billboard is a flat picture that always faces you.
type billboard struct {
	at         vec // the middle of its base
	wide, high float64
	art        *Sprite
	bright     float64 // 0 is lit by the room
	depth      float64
}

func (cv *Canvas) toView(p vec) (depth, across float64) {
	x, y := p.x-cv.at.x, p.y-cv.at.y
	return x*cv.fx + y*cv.fy, -x*cv.fy + y*cv.fx
}

func (cv *Canvas) sprites(g *Game) {
	var all []billboard
	for _, e := range g.Enemies {
		b := billboard{at: e.At, wide: e.Wide, high: e.High, art: e.Art[int(e.Walk*5)%2]}
		b.at.z += e.Hover + e.Afloat
		if e.Ranged {
			b.at.z += math.Sin(g.Time*2+e.At.x)*0.03 + 0.02
			b.art = e.Art[int(g.Time*3+e.At.x)%2]
			b.bright = e.Wind / e.Windup
		} else if e.Nest {
			b.art = e.Art[int(g.Time*2+e.At.y)%2]
			b.wide *= 1 + 0.03*math.Sin(g.Time*3)
			b.bright = e.Wind / e.Windup * 0.4
		} else if e.Boss {
			b.bright = e.Wind / e.Windup * 0.6
		} else if e.Wind > 0 {
			b.at.z += 0.12 * math.Sin(e.Wind/e.Windup*math.Pi)
			b.bright = 0.3
		}
		if e.Armoured {
			b.at.z += 0.02 * math.Abs(math.Sin(e.Walk*6))
			b.art = e.Art[0]
			toYou := math.Atan2(cv.at.y-e.At.y, cv.at.x-e.At.x)
			if math.Abs(turnTo(e.Face, toYou)) > math.Pi/2 {
				b.art = e.Art[1]
			}
			b.bright = e.Wind / e.Windup * 0.6
		}
		if e.Hurt > 0 && !g.shielded(e) {
			b.bright = 1
		}
		if e.Dead > 0 { // sink into a heap
			sink := min(1, e.Dead*4)
			b.at.z = e.At.z + e.Afloat + e.Hover*(1-sink)
			b.high *= 1 - 0.78*sink
			b.wide *= 1 + 0.35*sink
		}
		all = append(all, b)
	}
	for _, p := range g.Pickups {
		p.At.z += afloat(p.At, g.L.Over(p.At.x, p.At.y), 0.03)
		b := billboard{at: p.At, wide: 0.26, high: 0.2, art: clipArt, bright: 0.15}
		pulse := 0.3 + 0.3*math.Sin(g.Time*5)
		float := 0.1 + 0.04*math.Sin(g.Time*3)
		switch p.Item {
		case PowerCell:
			b = billboard{at: p.At, wide: 0.28, high: 0.36, art: cellArt, bright: pulse}
			b.at.z += float
		case RifleItem:
			b = billboard{at: p.At, wide: 0.6, high: 0.24, art: rifleItemArt, bright: pulse}
			b.at.z += float
		case Rounds:
			b.art, b.wide = roundsArt, 0.28
		case Grenades:
			b.art, b.wide = nadesArt, 0.32
		}
		all = append(all, b)
	}
	if g.L.Deck.Folds { // the long way round, too
		w := float64(g.L.W)
		for _, b := range all {
			b.at.x += math.Copysign(w, cv.at.x-b.at.x)
			all = append(all, b)
		}
	}
	for i := range all {
		all[i].depth, _ = cv.toView(all[i].at)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].depth > all[j].depth })
	for _, b := range all {
		cv.billboard(g.L, b)
	}
	for _, b := range g.Bolts {
		cv.ball(b.At, 0.085, Color{255, 170, 60})
	}
	for _, n := range g.Lobbed {
		cv.ball(n.At, 0.05, Color{150, 210, 90})
	}
	for _, b := range g.Blasts {
		k := b.For / blastShows
		cv.ball(b.At, 0.25+0.9*(1-k), Color{255, 90, 30}.mix(Color{255, 220, 120}, k).mul(0.3+0.7*k))
	}
	for _, b := range g.Bits {
		c := b.Col
		if !b.Glow {
			c = c.mul(0.6)
		}
		cv.ball(b.At, 0.014, c)
	}
}

func (cv *Canvas) billboard(l *Level, b billboard) {
	d, across := cv.toView(b.at)
	if d < 0.15 {
		return
	}
	scale := cv.focal / d
	cx, base := float64(cv.W)/2+across*scale, cv.mid-(b.at.z-cv.at.z)*scale
	w, h := b.wide*scale, b.high*scale
	in := l.Over(b.at.x, b.at.y)
	for y := max(0, int(base-h)); y < min(cv.H, int(base)+1); y++ {
		v := 1 - (base-float64(y)-0.5)/h
		if v < 0 || v >= 1 {
			continue
		}
		line := b.art.Rows[int(v*float64(b.art.H))]
		for x := max(0, int(cx-w/2)); x < min(cv.W, int(cx+w/2)+1); x++ {
			u := (float64(x)+0.5-cx)/w + 0.5
			if u < 0 || u >= 1 || cv.depth[y*cv.W+x] < d {
				continue
			}
			ch := line[int(u*float64(b.art.W))]
			if ch == '.' {
				continue
			}
			glow := 0.0
			if glowing[ch] {
				glow = 0.9
			}
			c := cv.shade(palette[ch], glow, in, d, 1.25)
			cv.Pix[y*cv.W+x] = c.mix(colWhite, b.bright*0.75)
		}
	}
}

func (cv *Canvas) ball(at vec, r float64, c Color) {
	d, across := cv.toView(at)
	if d < 0.12 {
		return
	}
	scale := cv.focal / d
	cx, cy := float64(cv.W)/2+across*scale, cv.mid-(at.z-cv.at.z)*scale
	size := max(0.6, r*scale)
	for y := max(0, int(cy-size)); y <= min(cv.H-1, int(cy+size)); y++ {
		for x := max(0, int(cx-size)); x <= min(cv.W-1, int(cx+size)); x++ {
			far := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) / size
			if i := y*cv.W + x; far < 1.05 && cv.depth[i] > d {
				cv.Pix[i] = c.mix(colWhite, max(0, 0.8-far)).mul(1 / (1 + 0.004*d*d))
			}
		}
	}
}

// weapon draws the pistol at the bottom of the view.
func (cv *Canvas) weapon(g *Game) {
	if g.Mode == Dead {
		return
	}
	size := max(1, float64(cv.H)/48)
	art := g.gun().Art
	if g.Weapon == rifle {
		size *= 1.2
	}
	w, h := float64(art.W)*size, float64(art.H)*size
	left := float64(cv.W)/2 - w/2 + math.Sin(g.Bob/2)*size*1.6 + size*2
	top := float64(cv.H) - h*0.86 + math.Abs(math.Cos(g.Bob/2))*size*1.2 + g.Kick*size*24
	if g.Reload > 0 { // dip out of sight and back
		top += math.Sin(math.Pi*g.Reload/g.gun().Reload) * h
	}
	if g.Punch > 0 {
		top -= math.Sin(math.Pi*g.Punch/0.25) * h * 0.4
	}
	in := g.L.Over(g.At.x, g.At.y)
	if g.Flash > 0 {
		cx, cy := left+w/2, top-size
		for y := max(0, int(cy-6*size)); y < min(cv.H, int(cy+3*size)); y++ {
			for x := max(0, int(cx-7*size)); x < min(cv.W, int(cx+7*size)); x++ {
				a := math.Atan2(float64(y)-cy, float64(x)-cx)
				r := math.Hypot(float64(x)-cx, float64(y)-cy) / (size * (4 + 2*math.Cos(a*6)))
				if r < 1 {
					i := y*cv.W + x
					cv.Pix[i] = cv.Pix[i].mix(Color{255, 230, 130}.mix(colWhite, 1-r), 1-r*r*0.6)
				}
			}
		}
	}
	for y := max(0, int(top)); y < cv.H; y++ {
		for x := max(0, int(left)); x < min(cv.W, int(left+w)+1); x++ {
			u, v := int(math.Floor((float64(x)+0.5-left)/size)), int(math.Floor((float64(y)+0.5-top)/size))
			if u < 0 || v < 0 || u >= art.W || v >= art.H || art.Rows[v][u] == '.' {
				continue
			}
			cv.Pix[y*cv.W+x] = cv.shade(palette[art.Rows[v][u]], 0, in, 0.6, 1)
		}
	}
}

const sensorRange = 8.0

// sensor is the motion tracker: up is ahead, and only what moves shows.
func (cv *Canvas) sensor(g *Game) {
	r := max(7, float64(cv.H)*0.15)
	cx, cy := r+2+float64(inset(cv.W)), float64(cv.H)-r-2
	ping := math.Mod(g.Time*0.8, 1) * r
	for y := int(cy - r); y <= int(cy+r); y++ {
		for x := int(cx - r); x <= int(cx+r); x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if d > r {
				continue
			}
			c := Color{10, 34, 30}
			if d > r-1 {
				c = Color{70, 170, 140}
			} else if math.Abs(d-ping) < 0.7 {
				c = Color{24, 84, 70}
			}
			i := y*cv.W + x
			cv.Pix[i] = cv.Pix[i].mix(c, 0.85)
		}
	}
	fx, fy := g.facing()
	for _, e := range g.Enemies {
		dx, dy := e.At.x-g.At.x, e.At.y-g.At.y
		if d := math.Hypot(dx, dy); e.Dead > 0 || e.Moved == 0 || d > sensorRange {
			continue
		}
		k := (r - 1.5) / sensorRange
		ahead, across := (dx*fx+dy*fy)*k, (-dx*fy+dy*fx)*k
		x, y := int(math.Round(cx+across)), int(math.Round(cy-ahead))
		c := Color{40, 60, 50}.mix(colRed, e.Moved/0.5)
		cv.Pix[y*cv.W+x] = c
		cv.Pix[y*cv.W+min(cv.W-1, x+1)] = c
	}
	cv.Pix[int(cy)*cv.W+int(cx)] = Color{220, 255, 235}
}
