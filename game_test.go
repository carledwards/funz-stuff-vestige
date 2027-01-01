package main

import (
	"math"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

const dt = 1.0 / tickRate

func ticks(g *Game, n int) {
	for i := 0; i < n; i++ {
		g.Tick(dt)
	}
}

// alone is a game in progress with nobody else aboard.
func alone(x, y, angle float64) *Game {
	g := NewGame(1)
	g.Start()
	g.Enemies = nil
	g.At, g.Angle = vec{x, y, g.L.Over(x, y).Floor}, angle
	return g
}

func sleeper(g *Game, k *Kind, x, y float64) *Enemy {
	e := &Enemy{Kind: k, At: vec{x, y, g.L.Over(x, y).Floor}, Life: k.Life, Side: 1}
	g.Enemies = append(g.Enemies, e)
	return e
}

func press(g *Game, c Cmd, n int) {
	handleKey(g, Key{Cmd: c})
	ticks(g, n)
	handleKey(g, Key{Cmd: c, Release: true})
}

const north, east, south, west = -math.Pi / 2, 0, math.Pi / 2, math.Pi

// onDeck5 is a game down there, with nobody else about.
func onDeck5(x, y, angle float64) *Game {
	g := NewGame(1)
	g.first = 1
	g.Start()
	g.Enemies = nil
	g.At, g.Angle = vec{x, y, g.L.Over(x, y).stand()}, angle
	return g
}

func TestTheDecksAreSound(t *testing.T) {
	for i, d := range decks {
		g := NewGame(1)
		g.setUp(i)
		dry := NewLevel(d)
		dry.Thrown = 2
		for n := 0; n < 60*10; n++ {
			dry.Tick(dt, func(x, y int) bool { return false })
		}
		far := dry.Field(int(d.Start.x), int(d.Start.y), true)
		walkable := func(x, y int) bool { return x >= 0 && y >= 0 && x < g.L.W && y < g.L.H && far[y*g.L.W+x] >= 0 }
		for y, row := range d.Map {
			if len(row) != len(d.Map[0]) {
				t.Fatalf("%s row %d is %d long", d.Name, y, len(row))
			}
			for x := range row {
				c := g.L.At(x, y)
				if c.Solid && !strings.ContainsRune("#TSIVWZRO", rune(c.Ch)) {
					t.Errorf("%s: no style for %q at %d,%d", d.Name, c.Ch, x, y)
				}
				if !c.Solid && !(d.Folds && !g.L.At(g.L.W-1-x, y).Solid && y > 0 && y < g.L.H-1) && (x == 0 || y == 0 || x == g.L.W-1 || y == g.L.H-1) {
					t.Errorf("%s: the hull is open at %d,%d", d.Name, x, y)
				}
				if strings.ContainsRune("TSIVWZ", rune(c.Ch)) && !walkable(x-1, y) && !walkable(x+1, y) && !walkable(x, y-1) && !walkable(x, y+1) {
					t.Errorf("%s: nobody can reach %q at %d,%d", d.Name, c.Ch, x, y)
				}
				if _, has := d.Logs[[2]int{x, y}]; has != (c.Ch == 'I') {
					t.Errorf("%s: the log at %d,%d doesn't match the map", d.Name, x, y)
				}
			}
		}
		for _, c := range d.Cast {
			at := g.L.Over(c.x, c.y)
			if !at.fits(at.stand(), 0) || !walkable(int(c.x), int(c.y)) {
				t.Errorf("%s: a %s is stuck at %.1f,%.1f", d.Name, c.k.Name, c.x, c.y)
			}
		}
		for _, p := range g.Pickups {
			if !walkable(g.L.wrap(int(math.Floor(p.At.x))), int(p.At.y)) {
				t.Errorf("%s: nobody can reach the pickup at %.1f,%.1f", d.Name, p.At.x, p.At.y)
			}
		}
	}
}

func TestPumpsOpenTheWayToTheCore(t *testing.T) {
	try := func(thrown int) *Game {
		g := onDeck5(15.5, 7.5, north)
		g.L.Thrown = thrown
		ticks(g, 60*6)
		press(g, CmdForward, 60*4)
		return g
	}
	for thrown := 0; thrown < 2; thrown++ {
		if g := try(thrown); g.At.y < 6 {
			t.Errorf("swam through with %d pumps on", thrown)
		}
	}
	if g := try(2); g.At.y > 3.9 {
		t.Errorf("still shut out with both on: %.1f, height %.2f", g.At.y, g.At.z)
	}
	g := onDeck5(4.5, 19.3, south)
	if g.Prompt() != "E: throw the pump switch" {
		t.Errorf("prompt %q", g.Prompt())
	}
	g.Use()
	g.Use() // once is enough
	if g.L.Thrown != 1 || len(g.Enemies) != 2 {
		t.Errorf("thrown %d, %d came", g.L.Thrown, len(g.Enemies))
	}
	g.At = vec{28.5, 19.3, 0}
	if g.Use(); g.Mission != Core {
		t.Error("both switches should send us to the core")
	}
}

func TestRifleAndSwitching(t *testing.T) {
	g := onDeck5(12.5, 23.5, east)
	g.Switch(rifle)
	if g.Weapon != pistol {
		t.Fatal("switched to a rifle we don't have")
	}
	g.Clip, g.Spare = 3, 11
	g.take(RifleItem)
	if g.Weapon != rifle || g.Clip != 30 || g.Spare != 60 || g.Nades != 4 {
		t.Errorf("rifle %d + %d, %d grenades", g.Clip, g.Spare, g.Nades)
	}
	g.take(Clips)
	g.Cooldown = 0
	g.held[CmdFire] = true
	ticks(g, 60)
	g.held[CmdFire] = false
	if n := 30 - g.Clip; n < 9 || n > 12 {
		t.Errorf("%d rounds in a second", n)
	}
	if handleKey(g, Key{Cmd: CmdPistol}); g.Clip != 3 || g.Spare != 19 {
		t.Errorf("pistol came back as %d + %d", g.Clip, g.Spare)
	}
}

func TestGrenades(t *testing.T) {
	g := onDeck5(11.5, 15.5, east)
	g.take(RifleItem)
	g.Cooldown = 0
	hit, far := sleeper(g, skitter, 16.5, 15.5), sleeper(g, skitter, 16.5, 19.5)
	handleKey(g, Key{Cmd: CmdGrenade})
	ticks(g, 120)
	if hit.Dead == 0 || far.Dead > 0 || g.Nades != 3 || g.Shield < 100 {
		t.Errorf("hit %d, far %d, shield %.0f", hit.Life, far.Life, g.Shield)
	}
	g = onDeck5(15.5, 15.5, east)
	g.blast(vec{16.4, 15.5, 0.05}) // too close
	if g.Shield >= 100 || g.Shield < 100-blastHurts {
		t.Errorf("our own grenade left %.0f", g.Shield)
	}
}

func TestWardenArmour(t *testing.T) {
	g := onDeck5(12.5, 15.5, east)
	e := sleeper(g, warden, 15.5, 15.5)
	e.Face = west
	g.Fire()
	front := warden.Life - e.Life
	e.Face, e.Life, g.Cooldown = east, warden.Life, 0
	g.Fire()
	if back := warden.Life - e.Life; front >= back || back != shotDamage {
		t.Errorf("front %d, back %d", front, back)
	}
	e.Face, e.Life = west, warden.Life
	g.blast(e.middle())
	if e.Life > warden.Life/2 {
		t.Error("armour should not stop a grenade")
	}
	g = onDeck5(12.5, 15.5, east) // it comes round slowly, then opens fire
	e = sleeper(g, warden, 17.5, 15.5)
	e.Face, e.Awake = east, true
	ticks(g, 60)
	if math.Abs(turnTo(e.Face, west)) < 1 {
		t.Error("it turned too fast to be flanked")
	}
	if ticks(g, 60*6); g.Shield >= 100 {
		t.Error("it never hit someone standing still")
	}
}

func TestLogsAndCheckpoint(t *testing.T) {
	g := onDeck5(13.5, 25.3, south)
	for i := 0; i < 2; i++ { // reading twice counts once
		g.Use()
		if g.Mode != Reading || g.Pages[0][0] != pilotLog[0][0] {
			t.Fatal("no log here")
		}
		g.PageFor = 1e6
		g.Next()
	}
	if g.Read != 1 || g.Mode != Playing {
		t.Errorf("read %d", g.Read)
	}
	g.Shield = 0
	ticks(g, 1)
	if g.Mode != Dead {
		t.Fatal("still alive")
	}
	ticks(g, 60)
	handleKey(g, Key{Cmd: CmdFire})
	if g.Mode != Playing || g.Deck != 1 || g.Shield != 100 {
		t.Errorf("came back on deck %d in mode %d", g.Deck, g.Mode)
	}
}

func TestBothEndings(t *testing.T) {
	for x, woke := range map[float64]bool{13.5: true, 17.5: false} {
		g := onDeck5(x, 1.3, north)
		g.Use()
		for i := 0; i < 5 && g.Mode == Reading; i++ {
			g.PageFor = 1e6
			g.Next()
		}
		if g.Mode != Playing || g.Deck != 2 || g.Woke != woke || !g.HasRifle && g.left(nest) != 3 {
			t.Fatalf("console at %.1f: mode %d, deck %d, woke %v", x, g.Mode, g.Deck, g.Woke)
		}
		g.board(g.carry(3))
		g.L.Unlock('X')
		g.Enemies = nil
		g.At = vec{15.5, 2.5, 0}
		ticks(g, 1)
		if last := g.Pages[len(g.Pages)-1][0]; strings.Contains(last, "100%") != woke {
			t.Errorf("console at %.1f ends with %q", x, last)
		}
		for i := 0; i < 5 && g.Mode == Reading; i++ {
			g.PageFor = 1e6
			g.Next()
		}
		if g.Mode != Won || g.Woke != woke {
			t.Errorf("console at %.1f: mode %d, woke %v", x, g.Mode, g.Woke)
		}
	}
}

func TestWalkingTurningAndWalls(t *testing.T) {
	g := alone(2, 3.5, east)
	press(g, CmdForward, 30)
	if g.At.x < 2.8 || math.Abs(g.At.y-3.5) > 0.01 {
		t.Errorf("walked to %.2f, %.2f", g.At.x, g.At.y)
	}
	g = alone(2, 3.5, east)
	press(g, CmdStepRight, 30)
	if g.At.y < 4.2 || math.Abs(g.At.x-2) > 0.01 {
		t.Errorf("right is south when facing east, but got to %.2f, %.2f", g.At.x, g.At.y)
	}
	g = alone(2, 3.5, east)
	press(g, CmdRight, 30)
	if g.Angle < 0.6 || g.Angle > 1.4 {
		t.Errorf("half a second turned %.2f", g.Angle)
	}
	g = alone(2, 3.5, north)
	press(g, CmdForward, 120)
	if g.At.y < 2+bodyRadius || g.At.y > 2.4 {
		t.Errorf("the wall let us to %.2f", g.At.y)
	}
}

func TestStepsLedgesAndCrates(t *testing.T) {
	g := alone(12.5, 4.5, north)
	press(g, CmdForward, 80)
	if g.At.z != 0.75 {
		t.Errorf("the steps led to height %.2f", g.At.z)
	}
	g = alone(16.5, 3.6, north)
	press(g, CmdForward, 60)
	if g.At.y < 3 {
		t.Error("walked straight up onto the platform")
	}
	g = alone(16.5, 2.5, south) // off the platform, then back at it
	press(g, CmdForward, 40)
	if g.At.z != 0 || g.At.y < 3 {
		t.Errorf("did not drop to the floor: %.2f at %.2f", g.At.z, g.At.y)
	}
	g = alone(16.5, 2.5, south)
	press(g, CmdForward, 13)
	press(g, CmdBack, 90)
	if g.At.y < 3 && g.At.z == 0.75 && g.At.y > 2.9 {
		t.Error("climbed back up a ledge from below")
	}
	g = alone(10.3, 14.5, east)
	press(g, CmdForward, 60)
	if g.At.x > 11 {
		t.Error("walked onto a crate")
	}
}

func TestJumpHeights(t *testing.T) {
	g := alone(16.5, 4.5, east)
	most, hops := 0.0, 0
	for i := 0; i < 60; i++ {
		if i == 0 || i == 15 { // the second press, in mid-air, does nothing
			handleKey(g, Key{Cmd: CmdJump})
		}
		was := g.At.z
		ticks(g, 1)
		most = max(most, g.At.z)
		if was == 0 && g.At.z > 0 {
			hops++
		}
	}
	if most < 0.45 || most > 0.55 || hops != 1 || g.At.z != 0 {
		t.Errorf("jumped %d times, %.2f high, ending at %.2f", hops, most, g.At.z)
	}
	leap := func(x, y, angle float64) *Game {
		g := alone(x, y, angle)
		handleKey(g, Key{Cmd: CmdForward})
		for i := 0; i < 60; i++ {
			if i%20 == 0 {
				handleKey(g, Key{Cmd: CmdJump})
			}
			ticks(g, 1)
		}
		return g
	}
	if g := leap(10.3, 14.5, east); g.At.x < 11 {
		t.Error("could not jump onto a low crate")
	}
	if g := leap(16.5, 3.8, north); g.At.y < 3 {
		t.Error("jumped straight up onto the platform")
	}
	if g := leap(23.3, 15.5, east); g.At.x > 24 {
		t.Error("jumped straight up onto the gantry")
	}
	for i, g := 0, leap(9.5, 4.5, west); i < 60; i++ { // a low ceiling
		ticks(g, 1)
		if c := g.L.Over(g.At.x, g.At.y); g.At.z+eyeHeight >= c.Ceil {
			t.Fatal("put our head through the ceiling")
		}
	}
}

func TestCrateShortcutToTheGantry(t *testing.T) {
	g := alone(20.2, 14.5, east)
	handleKey(g, Key{Cmd: CmdForward})
	for i := 0; i < 60*4 && g.At.x < 24.3; i++ {
		// Jump at the low crate, at the tall one, then off its far edge.
		if x := g.At.x; g.Ground == 0 && (x > 20.5 && x < 21 || x > 21.5 && x < 22 || x > 22.75) {
			handleKey(g, Key{Cmd: CmdJump})
		}
		ticks(g, 1)
	}
	if ticks(g, 30); g.At.x < 24 || g.At.z != 0.5 {
		t.Errorf("ended at %.2f, height %.2f", g.At.x, g.At.z)
	}
}

func TestSkittersAndJumping(t *testing.T) {
	g := alone(16.5, 4.5, east)
	e := sleeper(g, skitter, 17.2, 4.5)
	e.Awake = true
	for i := 0; i < 60*6; i++ { // jump as it winds up
		if e.Wind > e.Windup-0.2 {
			handleKey(g, Key{Cmd: CmdJump})
		}
		ticks(g, 1)
	}
	if g.Shield < 100 {
		t.Error("jumping did not clear the bite")
	}
	for y, row := range deck4 { // no crate is a safe place to stand
		for x := range row {
			if row[x] != 'b' && row[x] != 'B' {
				continue
			}
			for _, from := range [][2]float64{{14.5, 16.5}, {9.5, 13.5}, {23.5, 19.5}} {
				g := alone(float64(x)+0.5, float64(y)+0.5, east)
				e := sleeper(g, skitter, from[0], from[1])
				e.Awake = true
				if ticks(g, 60*15); g.Shield >= 100 {
					t.Errorf("safe on the crate at %d,%d: the skitter is at %.1f, %.1f, %.2f", x, y, e.At.x, e.At.y, e.At.z)
				}
			}
		}
	}
	g = alone(2, 3.5, east) // pushed off a ledge, it falls at a proper speed
	e = sleeper(g, skitter, 16.5, 3.5)
	e.At.z = 0.75
	if ticks(g, 30); e.At.z != 0 {
		t.Errorf("still floating at %.2f", e.At.z)
	}
}

func TestShiftUpWithoutReleases(t *testing.T) {
	g := alone(2, 3.5, east)
	handlePlain(g, tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModShift))
	ticks(g, 12)
	if g.At.z < 0.3 || g.At.x < 2.1 {
		t.Errorf("at %.2f, height %.2f", g.At.x, g.At.z)
	}
}

func TestDoors(t *testing.T) {
	g := alone(4.5, 4.5, east)
	d := g.L.At(5, 4).Door
	if g.Prompt() != "E: open" {
		t.Errorf("prompt %q", g.Prompt())
	}
	handleKey(g, Key{Cmd: CmdUse})
	ticks(g, 40)
	if d.Open != 1 {
		t.Fatal("the door did not open")
	}
	g.At.x = 5.5
	ticks(g, 60*8)
	if d.Open < 0.9 {
		t.Error("the door shut on someone")
	}
	g.At.x = 7.5
	ticks(g, 60*8)
	if d.Open != 0 {
		t.Error("the door stayed open")
	}
	g = alone(4.5, 4.5, east) // walking into one opens it too
	press(g, CmdForward, 120)
	if g.At.x < 6 {
		t.Errorf("stopped at the door, %.2f", g.At.x)
	}
	g = alone(16.5, 8.5, south) // locked
	press(g, CmdForward, 120)
	if g.At.y > 9 {
		t.Error("went through a locked door")
	}
}

func TestLiftCarriesYouUp(t *testing.T) {
	g := alone(24.5, 17.5, east)
	g.At.z = liftLow
	most := -1.0
	for i := 0; i < 60*8; i++ {
		ticks(g, 1)
		most = max(most, g.At.z)
	}
	if most < liftHigh-0.01 {
		t.Errorf("the lift took us to %.2f", most)
	}
}

func TestPistol(t *testing.T) {
	g := alone(12.5, 6.5, east)
	near, behind := sleeper(g, skitter, 15.5, 6.5), sleeper(g, skitter, 18.5, 6.5)
	aside := sleeper(g, skitter, 15.5, 8.5)
	g.Fire()
	if near.Life != skitter.Life-shotDamage || behind.Life != skitter.Life || aside.Life != skitter.Life {
		t.Error("a shot should hit the nearest thing in the sights, and only that")
	}
	g = alone(13.5, 5.5, east) // a pillar in between
	hid := sleeper(g, skitter, 15.5, 5.5)
	g.Fire()
	if hid.Life != skitter.Life {
		t.Error("shot through a pillar")
	}
	g = alone(12.5, 4.5, west)
	g.Spare = 5
	g.held[CmdFire] = true
	ticks(g, 60*9)
	if g.Shots != clipSize+5 || g.Clip != 0 || g.Spare != 0 {
		t.Errorf("fired %d, left with %d + %d", g.Shots, g.Clip, g.Spare)
	}
	e := sleeper(g, skitter, 11.7, 4.5)
	g.L.At(11, 4).Door.Going, g.L.At(11, 4).Door.Stays = true, true
	ticks(g, 60*3)
	if e.Dead == 0 {
		t.Error("fists did nothing")
	}
}

func TestEnemiesHuntAndHurt(t *testing.T) {
	g := alone(8.5, 4.5, east) // round a corner, through a shut door
	e := sleeper(g, skitter, 13.5, 6.5)
	e.Awake = true
	ticks(g, 60*8)
	if g.Shield >= 100 {
		t.Errorf("the skitter never arrived; it is at %.1f, %.1f", e.At.x, e.At.y)
	}
	g = alone(13.5, 8.5, east)
	sleeper(g, lantern, 18.5, 8.5)
	ticks(g, 60*4)
	if g.Shield >= 100 {
		t.Error("the lantern never hit someone standing still")
	}
	g = alone(8.5, 4.5, east)
	quiet := sleeper(g, skitter, 9.5, 7.5) // locked in
	g.Fire()
	ticks(g, 60)
	if quiet.Awake {
		t.Error("woke something behind a locked door")
	}
}

func TestStationRecharges(t *testing.T) {
	g := alone(12.5, 8.5, west)
	g.Shield = 20
	if g.Prompt() != "E: recharge your shield" {
		t.Errorf("prompt %q", g.Prompt())
	}
	g.Use()
	ticks(g, 60*3)
	if g.Shield != 100 || g.Charging {
		t.Errorf("shield %.0f", g.Shield)
	}
}

func TestKeysWithoutReleases(t *testing.T) {
	g := alone(2, 3.5, east)
	handleTap(g, CmdForward)
	ticks(g, 60)
	if g.At.x < 2.4 || g.At.x > 3.2 {
		t.Errorf("one tap walked %.2f", g.At.x-2)
	}
	if handleTap(g, CmdQuit) {
		t.Error("Q quit in the middle of a fight")
	}
	handleTap(g, CmdPause)
	was := g.Time
	ticks(g, 10)
	if g.Time != was || !handleTap(g, CmdQuit) {
		t.Error("pause should stop time and let Q quit")
	}
	g = alone(2, 3.5, east)
	handleKey(g, Key{Cmd: CmdForward})
	handleKey(g, Key{Cmd: CmdBlur})
	ticks(g, 60)
	if g.At.x > 2.1 {
		t.Error("kept walking after the terminal lost focus")
	}
}

func TestKittyKeys(t *testing.T) {
	for in, want := range map[string]Key{
		"119": {Cmd: CmdForward}, "119;1:3": {Cmd: CmdForward, Release: true}, "27": {Cmd: CmdPause},
		"99;5": {Cmd: CmdKill}, "13": {Cmd: CmdUse}, "101": {Cmd: CmdUse}, "32;1:2": {}, "57441;2": {Cmd: CmdJump}, "57447;1:3": {Cmd: CmdJump, Release: true}, "99": {Cmd: CmdJump},
	} {
		if got := decodeKitty(in, 'u'); got != want {
			t.Errorf("%s gave %+v", in, got)
		}
	}
	if decodeKitty("1;1:3", 'D') != (Key{Cmd: CmdLeft, Release: true}) {
		t.Error("arrow release")
	}
}

func TestDrawsEverywhere(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{64, 20}, {80, 24}, {100, 30}, {200, 60}, {40, 10}} {
		s.SetSize(size[0], size[1])
		cv := &Canvas{}
		draw(s, cv, NewGame(1))
		for n, d := range decks {
			g := NewGame(1)
			g.first = n
			g.Start()
			g.HasRifle, g.Nades, g.Blasts = true, maxNades, []Blast{{g.eye(), 0.2}}
			g.Switch(rifle)
			for y := range d.Map {
				for x := range d.Map[y] {
					if c := g.L.At(x, y); !c.Solid && size[0] < 100 {
						g.At, g.Angle = vec{float64(x) + 0.5, float64(y) + 0.5, c.stand()}, float64(x*7+y*3)
						cv.Resize(size[0], size[1]*2)
						cv.Draw(g)
					}
				}
			}
			draw(s, cv, g)
			for _, log := range d.Logs {
				g.show(log, nil)
				g.PageFor = 0.5
				draw(s, cv, g)
			}
			for _, m := range []Mode{Dead, Won} {
				g.Mode = m
				draw(s, cv, g)
			}
		}
	}
}

// bot plays through the same keys as a person: it knows the way, turns to face
// whatever it can see, and shoots.
type bot struct {
	g    *Game
	slow float64 // seconds to notice an enemy
	seen float64
	last *Enemy
	each func() // called every tick, for measuring
}

func (b *bot) hold(c Cmd, on bool) {
	if b.g.held[c] != on {
		handleKey(b.g, Key{Cmd: c, Release: !on})
	}
}

func (b *bot) face(x, y float64) float64 {
	fx, fy := b.g.facing()
	dx, dy := x-b.g.At.x, y-b.g.At.y
	off := math.Atan2(fx*dy-fy*dx, fx*dx+fy*dy)
	b.hold(CmdRight, off > 0.05)
	b.hold(CmdLeft, off < -0.05)
	return math.Abs(off)
}

// look finds the nearest enemy in view.
func (b *bot) look() *Enemy {
	g := b.g
	var foe *Enemy
	for _, e := range g.Enemies {
		if e.Dead == 0 && (e.Awake || flat(e.At, g.At) < 6) && g.L.Clear(g.eye(), e.middle()) &&
			(foe == nil || flat(e.At, g.At) < flat(foe.At, g.At)) {
			foe = e
		}
	}
	if foe != b.last {
		b.last, b.seen = foe, 0
	}
	return foe
}

func (b *bot) step(tx, ty int) {
	g, foe := b.g, b.look()
	b.seen += dt
	b.hold(CmdFire, false)
	if foe != nil && foe.Armoured && b.seen > b.slow && g.Nades > 0 && flat(foe.At, g.At) > 2.2 &&
		g.Cooldown == 0 && g.inSights(6) == foe {
		handleKey(g, Key{Cmd: CmdGrenade})
	}
	if foe != nil && b.seen > b.slow {
		empty := g.Clip+g.Spare+g.away.Clip+g.away.Spare == 0 // fists, then
		b.hold(CmdForward, empty && flat(foe.At, g.At) > 0.8)
		b.hold(CmdBack, !empty && flat(foe.At, g.At) < 1.6)
		b.face(foe.At.x, foe.At.y)
		b.hold(CmdFire, g.inSights(30) == foe)
		return
	}
	b.hold(CmdBack, false)
	if g.Clip < g.gun().Clip/2 {
		g.StartReload()
	}
	far := g.L.Field(tx, ty, true)
	x, y := int(g.At.x), int(g.At.y)
	gx, gy := float64(tx)+0.5, float64(ty)+0.5
	for _, a := range around {
		to, from := g.L.At(x+a[0], y+a[1]), g.L.At(x, y)
		if to.stand()-from.stand() > maxStep && to.Ch != 'L' && from.Ch != 'L' {
			continue // too high to climb
		}
		if n := far[(y+a[1])*g.L.W+g.L.wrap(x+a[0])]; n >= 0 && n < far[y*g.L.W+x] {
			gx, gy = float64(x+a[0])+0.5, float64(y+a[1])+0.5
			break
		}
	}
	b.hold(CmdForward, b.face(gx, gy) < 0.35)
}

// goal is where to go next, and which way to face there to use something.
func (b *bot) goal() (x, y int, face float64, use bool) {
	g := b.g
	if g.Shield < 45 || g.Charging { // the nearest panel we can walk to
		panels := []struct {
			x, y int
			face float64
		}{{12, 8, west}, {9, 17, west}}
		if g.Deck == 1 {
			panels[0].x, panels[0].y, panels[0].face = 19, 19, south
			panels[1].x, panels[1].y, panels[1].face = 23, 8, east
		}
		if g.Deck > 1 {
			panels = panels[:0]
			for i, c := range g.L.Cells {
				for n, a := range around {
					if x, y := i%g.L.W, i/g.L.W; c.Ch == 'S' && !g.L.At(x-a[0], y-a[1]).Solid {
						panels = append(panels, struct {
							x, y int
							face float64
						}{g.L.wrap(x - a[0]), y - a[1], []float64{east, west, south, north}[n]})
					}
				}
			}
		}
		far, best := g.L.Field(int(g.At.x), int(g.At.y), false), 1<<30
		for _, p := range panels {
			if n := far[p.y*g.L.W+p.x]; n >= 0 && n < best {
				x, y, face, best = p.x, p.y, p.face, n
			}
		}
		if best < 1<<30 {
			return x, y, face, true
		}
	}
	switch g.Mission {
	case FetchCell:
		return 28, 14, 0, false
	case Escape:
		return 29, 4, 0, false
	case FindMarrow:
		if !g.HasRifle {
			return 22, 23, 0, false
		}
		return 12, 19, south, true
	case Pumps:
		if !g.L.At(4, 20).On {
			return 4, 19, south, true
		}
		return 28, 19, south, true
	case Core:
		return 17, 1, north, true
	case Nests:
		far, best := g.L.Field(int(g.At.x), int(g.At.y), false), 1<<30
		for _, e := range g.Enemies {
			ex, ey := g.L.wrap(int(math.Floor(e.At.x))), int(e.At.y)
			if n := far[ey*g.L.W+ex]; e.Nest && e.Dead == 0 && n >= 0 && n < best {
				x, y, best = ex, ey, n
			}
		}
		return x, y, 0, false
	case Lift, Pod:
		return 15, 1, 0, false
	case Bridge, Fight:
		return 15, 11, 0, false
	}
	return 16, 1, north, true
}

// play goes on until it wins, dies or runs out of time.
func (b *bot) play(secs int, immortal bool) *Game {
	g := b.g
	handleKey(g, Key{Cmd: CmdFire})
	for i := 0; i < 60*secs && (g.Mode == Playing || g.Mode == Reading); i++ {
		if immortal {
			g.Shield = 100
		}
		x, y, face, use := b.goal()
		switch {
		case g.Mode == Reading:
			handleKey(g, Key{Cmd: CmdUse})
		case use && b.last == nil && int(g.At.x) == x && int(g.At.y) == y:
			b.hold(CmdForward, false)
			if b.face(g.At.x+math.Cos(face), g.At.y+math.Sin(face)) < 0.2 && !g.Charging {
				handleKey(g, Key{Cmd: CmdUse})
			}
			b.look()
		default:
			b.step(x, y)
		}
		ticks(g, 1)
		if b.each != nil {
			b.each()
		}
	}
	return g
}

func TestTheStoryCanBeFinished(t *testing.T) {
	for seed := int64(1); seed <= 4; seed++ {
		g := (&bot{g: NewGame(seed), slow: 0.25}).play(700, true)
		if g.Mode != Won || g.Woke {
			t.Errorf("seed %d: stuck on deck %d at %.1f, %.1f (height %.2f) trying to: %s", seed, g.Deck+4, g.At.x, g.At.y, g.At.z, orders[g.Mission])
		}
	}
}

func TestAmmoMeter(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(100, 30)
	g, cv := alone(2, 3.5, east), &Canvas{}
	g.Spare = 12
	for i := 0; i < 60*9; i++ {
		g.held[CmdFire] = i < 60*8
		ticks(g, 1)
		draw(s, cv, g)
		lit := 0
		for x := 77; x < 77+clipSize; x++ {
			r, _, st, _ := s.GetContent(x, 28)
			if f, _, _ := st.Decompose(); r != '▌' {
				t.Fatalf("no bar at %d", x)
			} else if red, _, _ := f.RGB(); red > 100 {
				lit++
			}
		}
		if lit != g.meter() || g.Reload <= 0 && lit != g.Clip {
			t.Fatalf("%d bars for %d rounds, reload %.2f", lit, g.Clip, g.Reload)
		}
	}
	if g.Shots != clipSize+12 {
		t.Errorf("fired %d", g.Shots)
	}
}

func TestHelpOnTitleAndPause(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{minCols, minLines}, {100, 30}} {
		s.SetSize(size[0], size[1])
		g := NewGame(1)
		for _, want := range []string{"press space to go aboard", "P to continue"} {
			draw(s, &Canvas{}, g)
			var screen strings.Builder
			for y := 0; y < size[1]; y++ {
				for x := 0; x < size[0]; x++ {
					r, _, _, _ := s.GetContent(x, y)
					screen.WriteRune(r)
				}
				screen.WriteByte(10)
			}
			for _, l := range strings.Split(screen.String(), "\n") { // nothing over the edge
				if i := strings.Index(l, "grenade,"); i >= 0 && !strings.Contains(l[i:], "●") {
					t.Errorf("%v: runs over the border: %q", size, l)
				}
			}
			for _, w := range []string{want, "sidestep", "grenade, with the rifle", "pistol, rifle", "SHIELD"} {
				if !strings.Contains(screen.String(), w) {
					t.Errorf("%v: no %q in\n%s", size, w, screen.String())
				}
			}
			g.Start()
			handleKey(g, Key{Cmd: CmdPause})
		}
	}
}

func TestLowAmmoWarning(t *testing.T) {
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(100, 30)
	for _, c := range []struct {
		gun, clip, spare int
		reload           float64
		red, hint        bool
	}{
		{pistol, 3, 10, 0, false, false}, {pistol, 2, 10, 0, true, true}, {pistol, 1, 0, 0, true, false},
		{pistol, 1, 10, 0.8, false, false}, {rifle, 8, 60, 0, false, false}, {rifle, 7, 60, 0, true, true},
	} {
		g := alone(2, 3.5, west)
		g.HasRifle, g.MsgFor = true, 0
		g.Weapon, g.Clip, g.Spare, g.Reload = c.gun, c.clip, c.spare, c.reload
		draw(s, &Canvas{}, g)
		_, _, st, _ := s.GetContent(77, 28)
		f, _, _ := st.Decompose()
		_, green, _ := f.RGB()
		hint := false
		for y := 0; y < 28; y++ {
			for x := 0; x < 90; x++ {
				a, _, _, _ := s.GetContent(x, y)
				b, _, _, _ := s.GetContent(x+1, y)
				hint = hint || a == 'R' && b == ':'
			}
		}
		if red := green < 100; red != c.red || hint != c.hint {
			t.Errorf("%+v: red %v, hint %v", c, red, hint)
		}
	}
}

func TestNothingHidesUnderWater(t *testing.T) {
	for _, thrown := range []int{0, 1, 2} {
		for _, k := range []*Kind{skitter, lantern, warden} {
			g := onDeck5(15.5, 9.5, north)
			g.L.Thrown = thrown
			ticks(g, 60*6)
			e := sleeper(g, k, 15.5, 7.5)
			e.Face, e.Rest = north, 1e9
			ticks(g, 1)
			if g.inSights(30) != e {
				t.Errorf("%d pumps on: a %s in the water can't be shot", thrown, k.Name)
			}
			draws := func() []Color {
				cv := &Canvas{}
				cv.Resize(100, 56)
				cv.at, cv.fx, cv.fy, cv.mid = g.eye(), 0, -1, 27
				for x := 0; x < cv.W; x++ {
					cv.column(g.L, x)
				}
				cv.sprites(g)
				return cv.Pix
			}
			with := draws()
			g.Enemies, g.Pickups = nil, nil
			shows := 0
			for i, c := range draws() {
				if c != with[i] {
					shows++
				}
			}
			if shows < 60 {
				t.Errorf("%d pumps on: only %d pixels of a %s show", thrown, shows, k.Name)
			}
		}
	}
}

func TestHitsShow(t *testing.T) {
	g := alone(12.5, 4.5, east)
	if g.Fire(); g.Struck > 0 {
		t.Error("a miss looked like a hit")
	}
	sleeper(g, skitter, 15.5, 4.5)
	g.Cooldown = 0
	if g.Fire(); g.Struck == 0 || g.Felled {
		t.Error("a hit should show")
	}
	g.Cooldown = 0
	if g.Fire(); !g.Felled {
		t.Error("a kill should show")
	}
}

func TestCoreGuardsStayPut(t *testing.T) {
	g := NewGame(1)
	g.first = 1
	g.Start()
	g.L.Thrown = 2
	g.At = vec{15.5, 8.5, -0.7}
	for i := 0; i < 60*12; i++ {
		g.Shield = 100
		ticks(g, 1)
	}
	for _, e := range g.Enemies {
		if e.Guards && g.L.Over(e.At.x, e.At.y).Ch != 'm' {
			t.Errorf("a %s left the core for %.1f, %.1f", e.Name, e.At.x, e.At.y)
		}
	}
}

func TestTheRifleIsHardToMiss(t *testing.T) {
	g := NewGame(1)
	g.first = 1
	g.Start()
	g.Enemies = nil
	if !strings.Contains(g.Msg, "gold door") || !strings.Contains(g.order(), "gold door") {
		t.Errorf("told %q, then %q", g.Msg, g.order())
	}
	press(g, CmdForward, 60*6) // straight ahead from where you land
	if !g.HasRifle {
		t.Errorf("walked to %.1f, %.1f without it", g.At.x, g.At.y)
	}
	if g.order() != orders[FindMarrow] {
		t.Errorf("still told to %q", g.order())
	}
}

func TestStickMouseAndTap(t *testing.T) {
	g := alone(2, 3.5, east)
	handleKey(g, Key{Cmd: CmdStick, X: 0.05, Y: 1})
	ticks(g, 30)
	if g.At.x < 2.8 || g.Angle != 0 {
		t.Errorf("pushing up went to %.2f, facing %.2f", g.At.x, g.Angle)
	}
	turned := func(x float64) float64 {
		g := alone(2, 3.5, east)
		handleKey(g, Key{Cmd: CmdStick, X: x})
		ticks(g, 30)
		return g.Angle
	}
	if a, b := turned(0.4), turned(1); a <= 0 || b < 3*a {
		t.Errorf("a small push turned %.2f and a full one %.2f", a, b)
	}
	g = alone(2, 3.5, east)
	if handleKey(g, Key{Cmd: CmdLook, X: 100}); math.Abs(g.Angle-100*lookSpeed) > 1e-9 {
		t.Errorf("the mouse turned us %.3f", g.Angle)
	}
	handleKey(g, Key{Cmd: CmdPause})
	was := g.Angle
	if handleKey(g, Key{Cmd: CmdLook, X: 100}); g.Angle != was {
		t.Error("the mouse turned us while paused")
	}
	if handleKey(g, Key{Cmd: CmdTap}); g.Paused {
		t.Error("a tap should carry on")
	}
	touch = true
	defer func() { touch = false }()
	g = alone(4.5, 4.5, east)
	if handleKey(g, Key{Cmd: CmdTap}); !g.L.At(5, 4).Door.Going {
		t.Error("a tap should open the door in front")
	}
	g = onDeck5(12.5, 23.5, east)
	g.take(RifleItem)
	handleKey(g, Key{Cmd: CmdSwap})
	if handleKey(g, Key{Cmd: CmdSwap}); g.Weapon != rifle {
		t.Error("two swaps should come back to the rifle")
	}
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{64, 36}, {120, 24}} { // a phone each way up
		s.SetSize(size[0], size[1])
		for _, m := range []Mode{Title, Playing, Reading, Dead, Won} {
			if g.Mode = m; m == Reading {
				g.show(hello, nil)
			}
			draw(s, &Canvas{}, g)
		}
	}
}

func TestViewTiltsToTheTarget(t *testing.T) {
	cv := &Canvas{}
	cv.Resize(100, 56)
	off := func(g *Game, e *Enemy) float64 { // rows from the sights to the target
		g.Kick = 0
		cv.Draw(g)
		d, _ := cv.toView(e.middle())
		return math.Abs(cv.mid - (e.middle().z-cv.at.z)*cv.focal/d - cv.sight)
	}
	for name, k := range map[string]*Kind{"skitter": skitter, "lantern": lantern, "warden": warden} {
		for _, far := range []float64{1.5, 3, 5} {
			g := onDeck5(11, 23.5, east)
			g.Bob = 0
			e := sleeper(g, k, 11+far, 23.5)
			e.Rest = 1e9
			g.Shield = 1e9
			for i := 0; i < 60; i++ {
				e.At.x, e.At.y = 11+far, 23.5
				g.Tick(1.0 / tickRate)
			}
			if r := off(g, e); r > 2 {
				t.Errorf("%s at %.1f is %.1f rows from the sights", name, far, r)
			}
			if g.Angle != east {
				t.Errorf("%s turned us sideways", name)
			}
		}
	}
	g := onDeck5(11, 23.5, east)
	e := sleeper(g, skitter, 11.4, 23.5)
	for i := 0; i < 60; i++ {
		was := g.Tilt
		if g.tilt(1.0 / tickRate); math.Abs(g.Tilt-was) > 0.04 {
			t.Fatal("the view jumped")
		}
	}
	if g.Tilt < -tiltMost || g.Tilt > -0.2 {
		t.Errorf("a skitter at our feet tilted us %.2f", g.Tilt)
	}
	e.Dead, e.At.y = 1, 20
	down := g.Tilt
	for i := 0; i < 15; i++ { // a quarter of a second without a target
		g.tilt(1.0 / tickRate)
	}
	if g.Tilt != down {
		t.Error("the view should wait before it levels")
	}
	for i := 0; i < 150; i++ {
		g.tilt(1.0 / tickRate)
	}
	if math.Abs(g.Tilt) > 0.01 {
		t.Errorf("still tilted %.3f", g.Tilt)
	}
}
