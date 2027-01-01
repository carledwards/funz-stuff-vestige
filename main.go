// Vestige: a first-person shooter for the terminal, set on an old ship with a
// computer that says it wants to help. Drawn with half-block pixels.
package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
)

const (
	tickRate = 60
	// Bigger terminals get a centred picture; past this size, the amount of
	// colour data per frame starts to slow terminals down.
	maxCols, maxLines = 150, 50
	minCols, minLines = 64, 20
	hudLines          = 2
)

var (
	touch bool // a phone browser, with a stick and buttons instead of keys
	mouse bool // a browser that can also steer by mouse
)

// inset is how far the instruments keep from the sides. A phone held sideways
// has its buttons there.
func inset(w int) int {
	if touch && w > 100 {
		return (w - 66) / 2
	}
	return 0
}

// key names what to press, which on a phone is the picture itself.
func key(name string) string {
	if touch {
		return "tap"
	}
	return name
}

func main() {
	deck := flag.Int("deck", 4, "the deck to start on, 4 to 7")
	flag.Parse()
	if *deck < 4 || *deck-4 >= len(decks) || flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := start(*deck - 4); err != nil {
		fmt.Fprintln(os.Stderr, "funz-stuff-vestige:", err)
		os.Exit(1)
	}
}

func run(s tcell.Screen, keys <-chan Key, seed int64, deck int) {
	events := make(chan tcell.Event, 64)
	quit := make(chan struct{})
	defer close(quit)
	go s.ChannelEvents(events, quit)

	g := NewGame(seed)
	g.first = deck
	cv := &Canvas{}
	const step = time.Second / tickRate
	frames, stop := newFrames(step)
	defer func() { stop() }()

	pace, skip, show := pacer{last: time.Now()}, false, redraw{}
	show.touch(time.Now())
	// wake restarts the frames, if they had stopped, when something happens.
	wake := func() {
		now := time.Now()
		show.touch(now)
		if frames == nil {
			frames, stop = newFrames(step)
			pace = pacer{last: now} // the time asleep doesn't count
		}
	}
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return
			}
			wake()
			switch ev := ev.(type) {
			case *tcell.EventResize:
				s.Clear()
				s.Sync()
			case *tcell.EventKey:
				if handlePlain(g, ev) {
					return
				}
			}
		case k := <-keys:
			wake()
			if handleKey(g, k) {
				return
			}
		case now := <-frames:
			for n := pace.steps(now, step); n > 0; n-- {
				g.Tick(1.0 / tickRate)
			}
			if skip {
				skip = false
				continue
			}
			if !show.due(g, now) {
				if show.asleep(g, now) {
					stop()
					frames = nil // a nil channel never delivers
				}
				continue
			}
			began := time.Now()
			draw(s, cv, g)
			showResting(resting(g) && g.Mode != Reading)
			// If the terminal can't keep up, drop to 30 fps rather than lag.
			skip = halveWhenSlow && time.Since(began) > step*8/10
		}
	}
}

// handleKey takes real press and release events.
func handleKey(g *Game, k Key) (quit bool) {
	switch {
	case k.Cmd == CmdBlur:
		g.ReleaseAll()
	case k.Cmd == CmdStick:
		g.stickX, g.stickY = 0, 0
		if g.Mode == Playing {
			g.stickX, g.stickY = k.X, k.Y
		}
	case k.Cmd == CmdLook:
		if g.Mode == Playing && !g.Paused {
			g.Angle += k.X * lookSpeed
		}
	case k.Release:
		g.held[k.Cmd] = false
	case k.Cmd >= CmdForward && k.Cmd <= CmdStepRight:
		g.held[k.Cmd] = g.Mode == Playing
	default:
		g.held[k.Cmd] = k.Cmd == CmdFire && g.Mode == Playing
		return handleTap(g, k.Cmd)
	}
	return false
}

// handlePlain takes keys from terminals that don't report releases. They can't
// say that shift was pressed alone, but shift+up gets through.
func handlePlain(g *Game, ev *tcell.EventKey) (quit bool) {
	if ev.Key() == tcell.KeyUp && ev.Modifiers()&tcell.ModShift != 0 {
		handleTap(g, CmdJump)
	}
	return handleTap(g, tcellCmd(ev))
}

// handleTap takes plain key input, where holding a key just repeats it.
func handleTap(g *Game, c Cmd) (quit bool) {
	playing := g.Mode == Playing && !g.Paused
	switch c {
	case CmdKill:
		return true
	case CmdQuit: // it sits next to W and E, so never in the middle of a fight
		if playing {
			g.say("P to pause, then Q to quit", 2)
		}
		return !playing
	case CmdPause:
		if g.Mode == Playing {
			g.Paused = !g.Paused
		}
	case CmdForward, CmdBack, CmdStepLeft, CmdStepRight, CmdLeft, CmdRight:
		if !playing {
			return false
		}
		opposite := map[Cmd]Cmd{CmdForward: CmdBack, CmdBack: CmdForward, CmdLeft: CmdRight, CmdRight: CmdLeft,
			CmdStepLeft: CmdStepRight, CmdStepRight: CmdStepLeft}[c]
		g.tapped[opposite] = 0
		g.tapped[c] = moveTap
		if c == CmdLeft || c == CmdRight {
			g.tapped[c] = turnTap
		}
	case CmdSwap:
		if playing {
			g.Switch(pistol + rifle - g.Weapon)
		}
	case CmdTap:
		switch {
		case g.Paused:
			g.Paused = false
		case !playing:
			return handleTap(g, CmdUse)
		case touch && g.Prompt() != "":
			g.Use()
		case touch:
			g.StartReload()
		}
	case CmdJump:
		if playing {
			g.Jump()
		}
	case CmdReload:
		if playing {
			g.StartReload()
		}
	case CmdGrenade:
		if playing {
			g.Launch()
		}
	case CmdPistol, CmdRifle:
		if playing {
			g.Switch(int(c - CmdPistol))
		}
	case CmdFire, CmdUse:
		switch {
		case g.Mode == Title, (g.Mode == Dead || g.Mode == Won) && g.Time-g.Ended > overPause:
			g.Start()
		case g.Mode == Reading:
			g.Next()
		case !playing:
		case c == CmdFire:
			g.Fire()
		default:
			g.Use()
		}
	}
	return false
}

func clock(secs float64) string { return fmt.Sprintf("%d:%02d", int(secs)/60, int(secs)%60) }

func draw(s tcell.Screen, cv *Canvas, g *Game) {
	sw, sh := s.Size()
	if sw < minCols || sh < minLines {
		s.Clear()
		text(s, 0, 0, fmt.Sprintf("Need %dx%d, have %dx%d", minCols, minLines, sw, sh), tcell.StyleDefault)
		g.Paused = g.Mode == Playing
		s.Show()
		return
	}
	frame.begin(s)
	s = &frame
	w, h := min(sw, maxCols), min(sh, maxLines)
	ox, oy := (sw-w)/2, (sh-h)/2
	hud := tcell.StyleDefault.Background(tcell.NewRGBColor(16, 20, 32)).Foreground(tcell.NewRGBColor(225, 232, 240))

	cv.Resize(w, (h-hudLines)*2)
	cv.Draw(g)
	for y := 0; y < h-hudLines; y++ {
		for x := 0; x < w; x++ {
			st := tcell.StyleDefault.
				Foreground(rgb(cv.Pix[2*y*w+x])).
				Background(rgb(cv.Pix[(2*y+1)*w+x]))
			s.SetContent(ox+x, oy+y, '▀', noExtras, st)
		}
	}
	drawHUD(s, ox, oy+h-hudLines, w, hud, g)

	mid := func(y int, str string, st tcell.Style) {
		text(s, ox+(w-len([]rune(str)))/2, y, str, st)
	}
	if g.Mode == Playing && !g.Paused {
		if g.MsgFor > 0 {
			mid(oy+2, "  "+g.Msg+"  ", hud.Bold(true).Foreground(rgb(colGold)))
		}
		if p := g.Prompt(); p != "" {
			if touch {
				p = strings.Replace(p, "E:", "tap:", 1)
			}
			mid(oy+(h-hudLines)*6/10, " "+p+" ", hud.Foreground(rgb(colGreen)))
		} else if g.low() && g.Spare > 0 {
			mid(oy+(h-hudLines)*6/10, " "+key("R")+": reload ", hud.Foreground(rgb(colRed)))
		}
	}
	switch {
	case g.Mode == Title:
		helpPanel(s, ox+w/2, oy+max(0, (h-20)/3), hud, g)
	case g.Paused:
		helpPanel(s, ox+w/2, oy+max(0, (h-20)/3), hud, g)
	case g.Mode == Reading:
		drawTerminal(s, ox+w/2, oy, h, g)
	case g.Mode == Dead:
		litPanel(s, ox+w/2, oy+h/4, hud, g.Time, "THE SHIP KEEPS YOU", "",
			orders[g.Mission], fmt.Sprintf("%d killed   %s", g.Kills, clock(g.Run)), "", key("space")+": back to the start of "+g.L.Deck.Name)
	case g.Mode == Won:
		best := "best time " + clock(g.Best)
		if g.Record {
			best = "new best time!"
		} else if g.skipped {
			best = "start from deck 4 to set a time"
		}
		title, how := "YOU GOT OUT", "The pod does not turn around."
		if g.Woke {
			title, how = "EVERYONE IS GOING HOME", "MARROW steers for Earth, with the hold full."
		}
		aim := 0
		if g.Shots > 0 {
			aim = 100 * g.Hits / g.Shots
		}
		litPanel(s, ox+w/2, oy+h/4, hud, g.Time, title, "",
			how, "",
			fmt.Sprintf("time %s   %d of %d killed   %d%% hits", clock(g.Run), g.Kills, g.Faced, aim),
			fmt.Sprintf("crew logs %d of %d", g.Read, logsAboard()),
			best, "", key("space")+" to play again")
	}
	s.Show()
}

// order is what to do next.
func (g *Game) order() string {
	if g.Mission == Pumps && g.L.Thrown == 1 {
		return "Throw the other pump switch"
	}
	if g.Deck == 1 && !g.HasRifle {
		return "Get the rifle: the gold door, where you landed"
	}
	if g.Mission == Nests {
		return "Destroy the nests: " + strconv.Itoa(g.left(nest)) + " left"
	}
	return orders[g.Mission]
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return strconv.Itoa(n) + " " + what + "s"
}

// low reports the last quarter of a magazine.
func (g *Game) low() bool { return g.Reload <= 0 && g.Clip <= g.gun().Clip/4 }

// meter is how many rounds to show. They count up as a reload goes in.
func (g *Game) meter() int {
	if g.Reload <= 0 {
		return g.Clip
	}
	n := min(g.gun().Clip-g.Clip, g.Spare)
	return g.Clip + int(float64(n)*(1-g.Reload/g.gun().Reload))
}

// The meters are drawn with block characters, which terminals draw themselves.
// Other symbols can come from a different font and not fit their cells.
func drawHUD(s tcell.Screen, ox, y, w int, st tcell.Style, g *Game) {
	blank := strings.Repeat(" ", w)
	text(s, ox, y, blank, st)
	text(s, ox, y+1, blank, st)
	grey := st.Foreground(tcell.NewRGBColor(140, 150, 170))
	dim := st.Foreground(tcell.NewRGBColor(56, 62, 80))

	const bars = 20
	blue := st.Foreground(tcell.NewRGBColor(80, 180, 255))
	if g.Shield < 35 {
		blue = st.Foreground(rgb(colRed))
	}
	left := ox + 2 + inset(w)
	text(s, left, y, "SHIELD", grey)
	for i := 0; i < bars; i++ {
		c := dim
		if float64(i)*100/bars < g.Shield {
			c = blue
		}
		s.SetContent(left+7+i, y, '▌', noExtras, c)
	}
	x := ox + w - 30 - inset(w)
	text(s, x, y, g.gun().Name, grey)
	gold := st.Foreground(rgb(colGold))
	loaded, c := g.meter(), gold
	if g.Reload > 0 {
		c = st.Foreground(tcell.NewRGBColor(150, 125, 60)) // still going in
	} else if g.low() {
		c = st.Foreground(rgb(colRed))
	}
	each := max(1, g.gun().Clip/10) // rounds to a bar
	for i := 0; i*each < g.gun().Clip; i++ {
		if i*each >= loaded {
			c = dim
		}
		s.SetContent(x+7+i, y, '▌', noExtras, c)
	}
	text(s, x+18, y, fmt.Sprintf("%2d + %d", loaded, g.Spare), st)
	if g.HasRifle {
		label := "G: GRENADES"
		if touch {
			label = "GRENADES"
		}
		text(s, x, y+1, label, grey)
		text(s, x+13, y+1, strings.Repeat("●", g.Nades)+strings.Repeat("·", maxNades-g.Nades), st.Foreground(tcell.NewRGBColor(150, 210, 90)))
	}
	if g.Mode != Title {
		text(s, left, y+1, "> "+g.order(), st.Foreground(rgb(colGreen)))
		for _, e := range g.Enemies {
			if !e.Boss || g.Mission != Fight {
				continue
			}
			for i := 0; i < 12; i++ { // how much of it is left
				c := dim
				if i*e.Kind.Life < e.Life*12 {
					c = st.Foreground(rgb(colRed))
				}
				s.SetContent(left+20+i, y+1, '▌', noExtras, c)
			}
		}
	}
}

// drawTerminal shows a page of MARROW's, typed out a letter at a time.
func drawTerminal(s tcell.Screen, cx, oy, h int, g *Game) {
	page := g.Pages[g.Page]
	const width = 50
	back := tcell.StyleDefault.Background(tcell.NewRGBColor(6, 26, 20)).Foreground(tcell.NewRGBColor(120, 240, 170))
	edge := back.Foreground(tcell.NewRGBColor(50, 130, 96))
	high := len(page) + 6
	x, y := cx-width/2, oy+max(0, (h-hudLines-high)/2)
	for i := 0; i < high; i++ {
		text(s, x, y+i, "│"+strings.Repeat(" ", width-2)+"│", edge)
	}
	text(s, x, y, "┌"+strings.Repeat("─", width-2)+"┐", edge)
	text(s, x, y+high-1, "└"+strings.Repeat("─", width-2)+"┘", edge)
	left, all := g.typed()
	done := left == all
	for i, l := range page {
		n := min(left, len(l))
		st := back
		if strings.HasPrefix(l, "MARROW:") || strings.HasPrefix(l, "VESTIGE") || strings.Contains(l, "LOG  //") {
			st = back.Bold(true).Foreground(tcell.NewRGBColor(220, 255, 235))
		}
		text(s, x+4, y+2+i, l[:n], st)
		if left -= n; left == 0 && n < len(l) {
			text(s, x+4+n, y+2+i, "█", back)
			break
		}
	}
	if done {
		more := key("space") + ": more"
		if g.Page == len(g.Pages)-1 {
			more = key("space") + ": step away"
		}
		text(s, x+width-4-len(more), y+high-2, more, edge)
	}
}

// helpPanel lists the controls in two aligned columns, on the title screen and
// while paused.
func helpPanel(s tcell.Screen, cx, y int, st tcell.Style, g *Game) {
	const width, keyCol, textCol = 47, 6, 20
	gold := st.Foreground(rgb(colGold)).Bold(true)
	grey := st.Foreground(tcell.NewRGBColor(165, 170, 185))
	name, line := "V E S T I G E", "The ship is empty. The computer is not."
	begin, foot := "press space to go aboard", "P pause   Q quit"
	if g.Paused {
		name, line = "P A U S E D", g.order()
		begin, foot = "P to continue", "Q to quit"
	}
	type row struct {
		key, what string // a row without a key is centred
		style     tcell.Style
	}
	rows := []row{
		{"", name, gold},
		{},
		{"", line, st},
		{},
		{"↑ ↓ or W S", "walk", gold},
		{"← →", "turn", gold},
		{"A D", "sidestep", gold},
		{"shift or C", "jump", gold},
		{"space", "shoot", gold},
		{"E", "use: doors, screens", gold},
		{"R", "reload", gold},
		{"G", "grenade, with the rifle", gold},
		{"1 2", "pistol, rifle", gold},
		{},
		{"", begin, gold},
		{"", foot, grey},
	}
	if mouse {
		rows = slices.Insert(rows, 11, row{"mouse", "click to look and shoot", gold})
	}
	if touch {
		begin, foot = "tap to go aboard", ""
		if g.Paused {
			begin = "tap to continue"
		}
		rows = []row{rows[0], {}, rows[2], {},
			{"stick", "up walks, sideways turns", gold},
			{"tap", "use: doors, screens", gold},
			{"FIRE", "hold to keep firing", gold},
			{"nade", "grenade, with the rifle", gold},
			{"gun", "pistol, rifle", gold}, {},
			{"", begin, gold}, {"", "reloading is automatic", grey}}
	}
	left := cx - width/2
	for i := 0; i < len(rows)+2; i++ {
		text(s, left, y+i, strings.Repeat(" ", width), st)
	}
	chaseLights(s, left, y, width, len(rows)+2, st, g.Time)
	for i, r := range rows {
		if r.key == "" {
			text(s, left+(width-len(r.what))/2, y+1+i, r.what, r.style)
			continue
		}
		text(s, left+keyCol, y+1+i, r.key, r.style)
		text(s, left+textCol, y+1+i, r.what, st)
	}
}
