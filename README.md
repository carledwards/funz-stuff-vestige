# Vestige

A first-person shooter for the terminal, in the spirit of the Mac shooters of the
mid-nineties. You came to strip an old ship. The crew is gone, the computer is
awake, and it would like a favour. Written in Go and drawn with half-block pixels.

**[Play it in your browser](https://carledwards.github.io/funz-stuff-vestige/)**, on a computer or a phone.

![A skitter taking a hit in the flooded pump room](docs/screenshots/water.png)

| | |
|---|---|
| ![The title screen](docs/screenshots/title.png) | ![Arriving on deck 5](docs/screenshots/deck5.png) |

## Play

Needs Go 1.22 or later.

    go run .            # from the beginning
    go run . -deck 6    # straight to a later deck, up to 7

| Key | |
|---|---|
| up / down (or W/S) | walk |
| left / right | turn |
| A / D | sidestep |
| shift (or C) | jump |
| space | shoot; hold to keep firing |
| E (or F, enter) | use doors, terminals and recharge stations |
| R | reload |
| G | launch a grenade, once you have the rifle |
| 1 / 2 | pistol / rifle |
| P or esc | pause; then Q quits |

- **The circle** is a motion sensor. Up is ahead, and it only shows what moves.
- **The crosshair turns red** when a shot will hit, and the view tilts up or down to
  the target. Height looks after itself.
- **Blue wall panels** recharge your shield. Stand at one and press E.
- **Lanterns** glow white before they fire. Step aside, or hit them first.
- **Jump** to clear a skitter's bite or get onto a low crate. Skitters can leap too.
- **Wardens** are armoured in front. Get behind them while they aim, or use a grenade.
- **Nests** keep hatching while you are near. Ignore the mites and go for the nest.
- **Glowing purple frames** mean the ship has folded: go out on one side of the deck and
  you come in on the other. So does everything else, shots included.
- **Crew logs** glow amber on the walls. They are worth reading before the end.
- Reaching a new deck is a checkpoint.
- Shots wake whatever can hear them.

Needs a terminal of at least 64x20 with true colour. 100x30 or more looks best.
Terminals that report key releases (Ghostty, kitty, WezTerm, recent iTerm2) let you
move, turn and shoot at once; elsewhere, each press lasts for a moment, and jumping is
C or shift+up, as shift alone can't be seen.

## In the browser

On a computer, use the keyboard, the mouse or both. Click the picture to look
around with the mouse: click fires, right-click throws a grenade, and Esc lets the
mouse go and pauses. Pick a screen size below the picture. X swaps guns.

On a phone, push the stick up to walk and sideways to turn, and tap the picture to
use doors and screens. The ⇄ button swaps the sides.

Add `?deck=6` to the address to start on a later deck, up to 7.

To build and try the page yourself:

    make web
    cd web && python3 -m http.server

Every push to `main` runs the tests and publishes the page.

## How it works

A deck is a grid of cells, each with its own floor and ceiling height, which is also
how doors, lifts and water work. `level.go` has the rules and deck 4, `decks.go` has
the other decks and who is where, `arms.go` has the weapons and the wardens, and
`late.go` has the nests and what is on the bridge. `render.go` walks one ray per column
through that grid from near to far. `textures.go` works out every surface as it is
drawn, and `story.go` is what the computer says.

## Test

    go test .

One of the tests plays the whole story through the same keys you use.

## License

MIT — see [LICENSE](LICENSE).
