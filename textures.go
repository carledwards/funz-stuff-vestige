package main

import "math"

// Surfaces are worked out on the spot. Detail fades with distance, where it
// would only shimmer.

func soften(c, plain Color, t float64) Color { return c.mix(plain, min(1, max(0, (t-3)/7))) }

func frac(v float64) float64 { return v - math.Floor(v) }

func noise(x, y int) float64 {
	n := uint32(x)*374761393 + uint32(y)*668265263
	n = (n ^ n>>13) * 1274126177
	return float64((n^n>>16)&1023) / 1023
}

// wallTex colours a wall: u runs along it, h is the height above your floor and
// z the height in the ship.
func wallTex(tex Tex, u, h, z float64, c *Cell, t, now float64) (Color, float64) {
	switch tex {
	case texPipes:
		plain := Color{128, 98, 78}
		col := plain
		switch band := frac(z*3 + 0.1); {
		case band < 0.12:
			col = Color{52, 40, 36}
		case band < 0.5:
			col = Color{168, 118, 80}.mul(0.75 + 0.5*math.Sin((band-0.12)/0.38*math.Pi))
		}
		if u < 0.06 || u > 0.94 {
			col = Color{92, 88, 92}
		}
		return soften(col, plain, t), 0
	case texHold:
		plain := Color{134, 122, 108}
		col := plain.mul(0.78 + 0.34*math.Abs(math.Sin(u*math.Pi*4)))
		if h < 0.16 {
			col = Color{44, 40, 40}
			if frac((u+h)*4) < 0.5 {
				col = Color{226, 172, 40}
			}
		} else if math.Abs(frac(z)-0.02) < 0.04 {
			col = Color{66, 60, 58}
		}
		return soften(col, plain, t), 0
	case texCloset:
		plain := Color{120, 84, 84}
		col := plain
		if noise(int(u*8), int(z*8)) > 0.6 {
			col = plain.mul(0.5)
		}
		return soften(col, plain, t), 0
	case texBay:
		if math.Abs(h-0.55) < 0.05 {
			return colGreen, 0.8
		}
		plain := Color{116, 140, 130}
		col := plain
		if u < 0.05 || math.Abs(u-0.5) < 0.02 || math.Abs(frac(h*2)-0.05) < 0.05 {
			col = plain.mul(0.5)
		}
		return soften(col, plain, t), 0
	case texDoor:
		h -= c.Door.Open * doorHeight // the panel slides up
		lamp := colGreen
		if c.Door.Locked {
			lamp = colRed
		}
		if c.Ch == 'A' && u > 0.12 && u < 0.88 && h > 0.14 && h < 0.86 && (h < 0.22 || h > 0.78 || u < 0.2 || u > 0.8) {
			return colGold.mul(0.75 + 0.25*math.Sin(now*4)), 1 // the weapons locker
		}
		if c.Ch == 'A' {
			lamp = colGold
		}
		if math.Abs(h-0.5) < 0.05 && math.Abs(u-0.5) < 0.3 {
			return lamp, 0.95
		}
		plain := Color{150, 156, 172}
		col := plain
		switch {
		case h < 0.1:
			col = Color{50, 48, 46}
			if frac(u*5+h*3) < 0.5 {
				col = Color{220, 170, 50}
			}
		case u < 0.07 || u > 0.93:
			col = Color{74, 78, 92}
		case math.Abs(frac(h*4)-0.5) < 0.1:
			col = Color{98, 102, 118}
		}
		return soften(col, plain, t), 0
	case texCrate:
		top := c.Floor - z
		if u < 0.08 || u > 0.92 || top < 0.05 || h < 0.05 {
			return Color{92, 78, 52}, 0
		}
		if math.Abs(u-0.5) < 0.16 && math.Abs(top-0.2) < 0.06 {
			return Color{210, 196, 150}, 0
		}
		return Color{156, 128, 78}, 0
	case texLift:
		if frac((u+z)*3) < 0.5 {
			return Color{236, 184, 44}, 0
		}
		return Color{48, 44, 42}, 0
	case texTerminal:
		if h > 0.2 && h < 0.8 && u > 0.12 && u < 0.88 {
			if h < 0.28 || h > 0.73 || u < 0.2 || u > 0.8 {
				return Color{62, 70, 82}, 0
			}
			line := int((h - 0.28) * 20)
			if frac((h-0.28)*20) < 0.55 && u < 0.3+0.45*noise(line, int(now*1.5)) {
				return Color{140, 255, 190}, 1
			}
			return Color{16, 78, 56}, 1
		}
	case texLog:
		if h > 0.32 && h < 0.74 && u > 0.28 && u < 0.72 {
			if h < 0.37 || h > 0.7 || u < 0.33 || u > 0.67 {
				return Color{84, 72, 52}, 0
			}
			if frac(h*18) < 0.5 && u < 0.36+0.28*noise(int(h*18), 3) {
				return Color{255, 206, 120}, 1
			}
			if c.On {
				return Color{52, 40, 22}, 1
			}
			return Color{110, 74, 26}.mul(0.8 + 0.3*math.Sin(now*4)), 1
		}
	case texSwitch:
		if h > 0.22 && h < 0.8 && u > 0.3 && u < 0.7 {
			lamp, lever := colRed, h > 0.5
			if c.On {
				lamp, lever = colGreen, h < 0.5
			}
			switch {
			case h < 0.27 || h > 0.75 || u < 0.35 || u > 0.65:
				return Color{220, 170, 50}, 0.3
			case math.Abs(u-0.5) < 0.05 && lever:
				return lamp, 1
			}
			return Color{34, 34, 40}, 0
		}
	case texIce:
		plain := Color{150, 176, 196}
		col := plain
		switch {
		case h < 0.1+0.16*noise(int(u*7), 2): // frost has crept up
			return Color{226, 240, 250}, 0.15
		case math.Abs(u-0.5) < 0.02 || u < 0.03 || math.Abs(frac(z*2)-0.05) < 0.05:
			col = plain.mul(0.6)
		case noise(int(u*12), int(z*12)) > 0.82:
			col = Color{205, 226, 240}
		}
		return soften(col, plain, t), 0
	case texWindow:
		if h > 0.25 && h < 2 && u > 0.04 && u < 0.96 {
			n := noise(int(u*26)+int(z*26)*31, 5)
			if n > 0.965 {
				return colWhite.mul(0.5 + 0.5*frac(n*977)), 1
			}
			return Color{8, 10, 28}.add(Color{34, 10, 48}.mul(max(0, math.Sin(u*3+z*2)))), 1
		}
		return Color{96, 98, 124}, 0
	case texConsole: // MARROW is on the left, and that one is awake
		if h > 0.15 && h < 1.2 && u > 0.1 && u < 0.9 {
			if h < 0.22 || h > 1.13 || u < 0.17 || u > 0.83 {
				return Color{66, 58, 84}, 0
			}
			col := Color{190, 120, 255}
			if c.Ch == 'Z' {
				col = Color{90, 110, 150}
			}
			r := math.Hypot(u-0.5, h-0.68)
			return col.mul(0.4 + 0.5*max(0, math.Sin(r*26-now*3))), 1
		}
	case texReactor:
		if u < 0.06 || u > 0.94 {
			return Color{70, 62, 60}, 0
		}
		return Color{255, 130, 50}.mul(0.5 + 0.35*math.Sin(z*9-now*5) + 0.1*math.Sin(u*20)), 0.9
	case texCore:
		plain := Color{104, 92, 132}
		if math.Abs(u-0.5) < 0.05 {
			return Color{180, 120, 255}.mul(0.45 + 0.5*max(0, math.Sin(z*5-now*4))), 0.9
		}
		col := plain
		if u < 0.05 || math.Abs(frac(h*2.5)-0.05) < 0.06 {
			col = plain.mul(0.45)
		}
		return soften(col, plain, t), 0
	case texQuarters:
		plain := Color{142, 128, 110}
		col := plain
		switch {
		case h < 0.34:
			col = Color{96, 70, 54}
		case math.Abs(h-0.36) < 0.03:
			col = Color{60, 50, 46}
		case u > 0.3 && u < 0.7 && h > 0.5 && h < 0.75:
			col = Color{70, 78, 98} // a dead screen
		case u < 0.04:
			col = Color{80, 72, 66}
		}
		return soften(col, plain, t), 0
	case texStation:
		if h > 0.15 && h < 0.85 && u > 0.25 && u < 0.75 {
			if h < 0.22 || h > 0.78 || u < 0.33 || u > 0.67 {
				return Color{70, 78, 96}, 0
			}
			pulse := 0.6 + 0.4*math.Sin(h*14-now*6)
			return Color{60, 170, 255}.mul(pulse), 1
		}
	}
	// Plain hull panels with a strip of light.
	if strip := frac(h) - 0.86; math.Abs(strip) < 0.035 && u > 0.1 && u < 0.9 {
		return Color{150, 225, 255}, 0.85
	}
	plain := Color{124, 134, 156}
	col := plain
	switch {
	case h < 0.08:
		col = Color{60, 66, 84}
	case u < 0.04 || math.Abs(u-0.5) < 0.025 || math.Abs(frac(h)-0.42) < 0.03:
		col = Color{72, 80, 100}
	case u > 0.5 && frac(h) < 0.4:
		col = Color{108, 118, 142}
	}
	return soften(col, plain, t), 0
}

func floorTex(c *Cell, cx, cy int, x, y, t, now float64) (Color, float64) {
	u, v := frac(x), frac(y)
	if c.Style != nil && c.Pad {
		if r := math.Hypot(x-29, y-5); frac(r*2-now) < 0.4 {
			return Color{120, 255, 160}, 0.9
		}
		return Color{30, 96, 60}, 0.6
	}
	if c.Style != nil && c.Wet && c.Water > c.Floor {
		wave := math.Sin(x*5+now*1.6) + math.Sin(y*6.5-now*1.3) + math.Sin((x+y)*3.1+now)
		col := Color{30, 84, 104}.mix(Color{90, 190, 200}, max(0, wave-1)*0.5)
		return soften(col, Color{34, 92, 110}, t), 0.12
	}
	plain := Color{92, 94, 104}
	col := plain
	if (cx+cy)%2 == 0 {
		col = Color{112, 114, 124}
	}
	if c.Ch == 'L' && (u < 0.12 || u > 0.88 || v < 0.12 || v > 0.88) {
		return Color{236, 184, 44}, 0.2
	}
	if u < 0.05 || v < 0.05 {
		col = Color{54, 56, 66}
	}
	return soften(col, plain, t), 0
}

func ceilTex(c *Cell, x, y, t float64) (Color, float64) {
	u, v := frac(x), frac(y)
	if math.Abs(u-0.5) < 0.16 && math.Abs(v-0.5) < 0.16 && c.Style != nil && c.Door == nil && (int(x)+int(y))%2 == 0 {
		return Color{230, 235, 240}.tint(c.Light), 0.8
	}
	plain := Color{76, 78, 90}
	col := plain
	if u < 0.05 || v < 0.05 {
		col = Color{44, 46, 56}
	}
	return soften(col, plain, t), 0
}
