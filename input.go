package main

import (
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

type Cmd int

const (
	CmdNone Cmd = iota
	CmdForward
	CmdBack
	CmdLeft // turn
	CmdRight
	CmdStepLeft // sidestep
	CmdStepRight
	CmdJump
	CmdFire
	CmdUse
	CmdReload
	CmdGrenade
	CmdPistol
	CmdRifle
	CmdPause
	CmdQuit
	CmdKill  // Ctrl-C, which always quits
	CmdBlur  // terminal lost focus, so key releases will not reach us
	CmdSwap  // the other gun
	CmdTap   // the picture was clicked or tapped
	CmdStick // the phone's stick moved
	CmdLook  // the mouse moved
	cmdCount
)

type Key struct {
	Cmd     Cmd
	Release bool
	X, Y    float64 // for CmdStick and CmdLook
}

// The kitty keyboard protocol reports real key presses and releases. Terminals
// without it ignore these, and we fall back to ordinary key-repeat input.
const (
	keysOn  = "\x1b[>11u\x1b[?u\x1b[?1004h" // enable, ask if it worked, report focus
	keysOff = "\x1b[?1004l\x1b[<u"
)

// gameTty sits between tcell and the terminal. Once the terminal confirms the
// kitty protocol it takes over all key input, which tcell cannot decode.
type gameTty struct {
	tcell.Tty
	keys    chan Key
	kitty   atomic.Bool
	pending string
}

// Write wraps each frame in a synchronized update so it appears all at once.
func (t *gameTty) Write(p []byte) (int, error) {
	buf := make([]byte, 0, len(p)+16)
	buf = append(buf, "\x1b[?2026h"...)
	buf = append(buf, p...)
	buf = append(buf, "\x1b[?2026l"...)
	if _, err := t.Tty.Write(buf); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (t *gameTty) Read(p []byte) (int, error) {
	n, err := t.Tty.Read(p)
	if n == 0 || err != nil {
		return n, err
	}
	return copy(p, t.filter(string(p[:n]))), nil
}

var (
	kittyReply = regexp.MustCompile(`\x1b\[\?(\d+)u`)
	focusEvent = regexp.MustCompile(`\x1b\[[IO]`)
	csi        = regexp.MustCompile(`^\x1b\[([0-9;:?<>]*)([@-~])`)
	csiPartial = regexp.MustCompile(`^\x1b(\[[0-9;:?<>]*)?$`)
)

// filter consumes what it understands and returns the bytes meant for tcell.
func (t *gameTty) filter(in string) string {
	if !t.kitty.Load() {
		loc := kittyReply.FindStringSubmatchIndex(in)
		if loc == nil {
			return focusEvent.ReplaceAllString(in, "")
		}
		flags, _ := strconv.Atoi(in[loc[2]:loc[3]])
		before, after := in[:loc[0]], in[loc[1]:]
		if flags&2 == 0 {
			return before + after
		}
		t.kitty.Store(true)
		t.filter(after)
		return before
	}
	s := t.pending + in
	t.pending = ""
	for s != "" {
		if m := csi.FindStringSubmatch(s); m != nil {
			if k := decodeKitty(m[1], m[2][0]); k.Cmd != CmdNone {
				t.keys <- k
			}
			s = s[len(m[0]):]
		} else if csiPartial.MatchString(s) {
			t.pending = s
			break
		} else {
			s = s[1:]
		}
	}
	return ""
}

// decodeKitty handles "code;modifiers:event" followed by a final letter.
func decodeKitty(params string, final byte) Key {
	fields := strings.Split(params, ";")
	code, _ := strconv.Atoi(strings.Split(fields[0], ":")[0])
	mods, event := 1, 1
	if len(fields) > 1 {
		me := strings.Split(fields[1], ":")
		if v, err := strconv.Atoi(me[0]); err == nil {
			mods = v
		}
		if len(me) > 1 {
			event, _ = strconv.Atoi(me[1])
		}
	}
	if event == 2 { // auto-repeat: we track held keys ourselves
		return Key{}
	}
	k := Key{Release: event == 3}
	const alt, ctrl, super = 2, 4, 8
	switch {
	case final == 'O' && params == "":
		k.Cmd = CmdBlur
	case final == 'D':
		k.Cmd = CmdLeft
	case final == 'C':
		k.Cmd = CmdRight
	case final == 'A':
		k.Cmd = CmdForward
	case final == 'B':
		k.Cmd = CmdBack
	case final != 'u':
	case code == 57441, code == 57447: // either shift, by itself
		k.Cmd = CmdJump
	case code == 'c' && (mods-1)&ctrl != 0:
		k.Cmd = CmdKill
	case code == 27:
		k.Cmd = CmdPause
	case code == 13:
		k.Cmd = CmdUse
	case k.Release || (mods-1)&(alt|ctrl|super) == 0:
		k.Cmd = runeCmd(rune(code))
	}
	return k
}

func runeCmd(ch rune) Cmd {
	switch unicode.ToLower(ch) {
	case 'w':
		return CmdForward
	case 's':
		return CmdBack
	case 'a':
		return CmdStepLeft
	case 'd':
		return CmdStepRight
	case 'c':
		return CmdJump
	case ' ':
		return CmdFire
	case 'e', 'f':
		return CmdUse
	case 'g':
		return CmdGrenade
	case '1':
		return CmdPistol
	case '2':
		return CmdRifle
	case 'x':
		return CmdSwap
	case 'r':
		return CmdReload
	case 'p':
		return CmdPause
	case 'q':
		return CmdQuit
	}
	return CmdNone
}

func tcellCmd(ev *tcell.EventKey) Cmd {
	switch ev.Key() {
	case tcell.KeyCtrlC:
		return CmdKill
	case tcell.KeyEscape:
		return CmdPause
	case tcell.KeyLeft:
		return CmdLeft
	case tcell.KeyRight:
		return CmdRight
	case tcell.KeyUp:
		return CmdForward
	case tcell.KeyDown:
		return CmdBack
	case tcell.KeyEnter:
		return CmdUse
	case tcell.KeyRune:
		return runeCmd(ev.Rune())
	}
	return CmdNone
}
