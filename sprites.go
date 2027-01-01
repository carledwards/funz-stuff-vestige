package main

type Sprite struct {
	W, H int
	Rows []string
}

func art(rows ...string) *Sprite { return &Sprite{len(rows[0]), len(rows), rows} }

var palette = map[byte]Color{
	'k': {34, 30, 44}, 'm': {92, 128, 60}, 'M': {142, 190, 84}, 'r': {255, 70, 50}, 'w': {235, 235, 200},
	'p': {84, 60, 132}, 'P': {128, 96, 188}, 'o': {240, 140, 40}, 'O': {255, 200, 80}, 'W': {255, 246, 210},
	'g': {52, 58, 72}, 'G': {150, 160, 180}, 'd': {74, 82, 100}, 'D': {108, 118, 140},
	'h': {60, 44, 34}, 'H': {132, 96, 62}, 's': {40, 58, 84}, 'S': {70, 100, 140},
	'c': {40, 190, 230}, 'C': {170, 245, 255}, 'y': {230, 180, 60}, 'Y': {255, 226, 130},
}

// mirror makes a picture from its left half.
func mirror(half ...string) *Sprite {
	var rows []string
	for _, l := range half {
		r := []byte(l)
		for i := len(l) - 1; i >= 0; i-- {
			r = append(r, l[i])
		}
		rows = append(rows, string(r))
	}
	return art(rows...)
}

var shepherdHalf = []string{
	"........kkk", ".......kPPP", "......kPpkk", "......kpkrr", "......kpkrr", "......kPpkk",
	"...kkkkPPPP", "..kPPPPppkk", ".kPPPPpkkoo", ".kPPPpkkoOO", "kPPPkpkoOWW", "kPPk.pkoOWW",
	"kPk..ppkoOO", "kPk..pPpkoo", "kPk..pPPpkk", "rPk..kPPPpp", ".k...kpPPPp", ".....kpPPpP",
	"....kppPPpP", "....kpPPpPP", "...kppPpPPp", "...kkkkkkkk",
}

// glowing colours are as bright in the dark.
var glowing = map[byte]bool{'r': true, 'o': true, 'O': true, 'W': true, 'c': true, 'C': true, 'Y': true}

var (
	skitterArt = [2]*Sprite{art(
		"..k..........k..",
		".k.k..mmmm..k.k.",
		"k..kmmMMMMmmk..k",
		"k..mMrrMMrrMm..k",
		"..kmMrrMMrrMmk..",
		".k.mMMMMMMMMm.k.",
		"k..kmmwwwwmmk..k",
		"k...k..ww..k...k",
		"k..k........k..k",
	), art(
		"...k........k...",
		"..k.k.mmmm.k.k..",
		".k..mmMMMMmm..k.",
		".k.mMrrMMrrMm.k.",
		".kkmMrrMMrrMmkk.",
		"k..mMMMMMMMMm..k",
		"k.k.mmwwwwmm.k.k",
		"k.k...wwww...k.k",
		"..k..........k..",
	)}
	miteArt = [2]*Sprite{art(
		"k..mMMm..k",
		".kmMrrMmk.",
		"k.mMMMMm.k",
		".k.mwwm.k.",
		"k..k..k..k",
	), art(
		".k.mMMm.k.",
		"k.mMrrMm.k",
		".kmMMMMmk.",
		"k..mwwm..k",
		".k.k..k.k.",
	)}
	nestArt = [2]*Sprite{mirror(
		"......kk", "....kkmm", "...kmMMm", "..kmMwwM", "..kMwOOw", ".kmMwOOw",
		".kMmMwwM", ".kMwwMMm", "kmMwOwMm", "kmMwwMmM", "kkmMMmmM", "k.kkkkkk",
	), mirror(
		"......kk", "....kkMm", "...kmMMM", "..kmMwwM", "..kMwWOw", ".kmMwOWw",
		".kMMMwwM", ".kMwwMmm", "kmMwWwMm", "kmMwwMMM", "kkmMMmmM", "k.kkkkkk",
	)}
	shepherdArt = [2]*Sprite{mirror(shepherdHalf...), mirror(shepherdHalf...)}
	lanternArt  = [2]*Sprite{art(
		"....pppp....",
		"..ppPPPPpp..",
		".pPPPPPPPPp.",
		".pPkooookPp.",
		"pPkoOOOOokPp",
		"pPkoOWWOokPp",
		"pPkoOWWOokPp",
		"pPkoOOOOokPp",
		".pPkooookPp.",
		".pPPkkkkPPp.",
		"..pPpPPpPp..",
		"..p.pP.p..p.",
		"..p.p..p..p.",
		".p..p...p..p",
		".p...p..p...",
	), art(
		"....pppp....",
		"..ppPPPPpp..",
		".pPPPPPPPPp.",
		".pPkooookPp.",
		"pPkoOOOOokPp",
		"pPkoOWWOokPp",
		"pPkoOWWOokPp",
		"pPkoOOOOokPp",
		".pPkooookPp.",
		".pPPkkkkPPp.",
		"..pPpPPpPp..",
		".p..p.Pp.p..",
		".p.p...p.p..",
		"..pp..p...p.",
		"...p..p...p.",
	)}
	cellArt = art(
		".gGGg.",
		"gCCCCg",
		"gcCCcg",
		"gcCCcg",
		"gcCCcg",
		"gCCCCg",
		".gGGg.",
	)
	clipArt = art(
		".YY.YY.",
		".yy.yy.",
		"ggggggg",
		"gDDDDDg",
		"ggggggg",
	)
	wardenArt = [2]*Sprite{art(
		".....kkkkkk.....",
		"....kDDDDDDk....",
		"....kDrrrrDk....",
		"....kDDDDDDk....",
		"..kkkdDDDDdkkk..",
		".kGGGkddddkGGGk.",
		"kGGGGGkkkkGGGGGk",
		"kGDDGGGGGGGGDDGk",
		"kGDDGDDDDDDGDDGk",
		"kGGGGDGGGGDGGGGk",
		".kkkGDGyyGDGkkk.",
		"..kDGDGyyGDGDk..",
		"..kDGDGGGGDGDk..",
		"..kDkGDDDDGkDk..",
		"..kkkGGGGGGkkk..",
		"....kDDkkDDk....",
		"....kDDkkDDk....",
		"...kGDDkkDDGk...",
		"...kGGGkkGGGk...",
		"...kkkkkkkkkk...",
	), art(
		".....kkkkkk.....",
		"....kddddddk....",
		"....kdDDDDdk....",
		"....kddddddk....",
		"..kkkdkkkkdkkk..",
		".kDDDkkkkkkDDDk.",
		"kDDDkoOOOOokDDDk",
		"kDdDkOOWWOOkDdDk",
		"kDdDkkkkkkkkDdDk",
		"kDDDkoOOOOokDDDk",
		".kkkkOOWWOOkkkk.",
		"..kdkkkkkkkkdk..",
		"..kdkoOOOOokdk..",
		"..kdkkkkkkkkdk..",
		"..kkkddddddkkk..",
		"....kddkkddk....",
		"....kddkkddk....",
		"...kDddkkddDk...",
		"...kDDDkkDDDk...",
		"...kkkkkkkkkk...",
	)}
	roundsArt = art(
		"gggggggg",
		"gyYyYyYg",
		"gyYyYyYg",
		"gHHHHHHg",
		"gHHHHHHg",
		"gggggggg",
	)
	nadesArt = art(
		"..gg...gg..",
		".mMMm.mMMm.",
		".MMMM.MMMM.",
		".mMMm.mMMm.",
		"ggggggggggg",
		"gdddddddddg",
	)
	rifleItemArt = art(
		"..............GG",
		"gGGGGGGGGGGGGGGG",
		"gDDDDDDDcCDDDD..",
		"HHHggDDDggDDDD..",
		"HHH..gg....gg...",
		"HH...gg.........",
	)
	rifleArt = art(
		".......gggg.......",
		"......gGkkGg......",
		"......gGGGGg......",
		".....ggDDDDgg.....",
		".....gGDkkDGg.....",
		".....gGDDDDGg.....",
		"....ggdDDDDdgg....",
		"...hggdDccDdggh...",
		"..hHggdDDDDdggHh..",
		".hHHhgdDDDDdghHHh.",
		".hHHHhddddddhHHHh.",
		".hHHHHhhhhhhHHHHh.",
		"..hHHHHHHHHHHHHh..",
		"..sSSSSSSSSSSSSs..",
		".sSSSSSSSSSSSSSSs.",
		".sSSSSSSSSSSSSSSs.",
		".sSSSSSSSSSSSSSSs.",
	)
	gunArt = art(
		".....gggg.....",
		"....gGGGGg....",
		"....gGkkGg....",
		"....gGGGGg....",
		"....gDDDDg....",
		"....gdDDdg....",
		"...hgdDDdgh...",
		"..hHgdDDdgHh..",
		".hHHhddddhHHh.",
		".hHHHhhhhHHHh.",
		".hHHHHHHHHHHh.",
		"..hHHHHHHHHh..",
		"..sSSSSSSSSs..",
		".sSSSSSSSSSSs.",
		".sSSSSSSSSSSs.",
		".sSSSSSSSSSSs.",
		".sSSSSSSSSSSs.",
	)
)
