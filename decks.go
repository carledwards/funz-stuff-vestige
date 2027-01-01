package main

import "math"

// Deck is one level: its map, who is waiting there and what is lying about.
type Deck struct {
	Name     string
	Map      []string
	Start    vec
	Angle    float64
	Mission  Mission // the first of its orders
	Hello    string
	Cast     []Part
	Supplies []Pickup
	Logs     map[[2]int][][]string // by the wall they are on
	Folds    bool                  // its west and east sides are joined
}

type Part struct {
	k    *Kind
	x, y float64
}

var decks = []*Deck{{
	Name:    "DECK 4",
	Map:     deck4,
	Start:   vec{2, 3.5, 0},
	Mission: FindTerminal,
	Hello:   "Something is moving out there",
	Cast: []Part{
		{skitter, 8.5, 5.5},                                              // the nook
		{skitter, 19.5, 7.5}, {skitter, 13.5, 8.5}, {lantern, 16.5, 2.5}, // the hall
		{skitter, 10.5, 18.5}, {skitter, 19.5, 15.5}, {skitter, 14.5, 18.5}, {lantern, 21.5, 16.5}, {lantern, 11.5, 13.5}, // the hold
		{lantern, 26.5, 18.5}, {skitter, 27.5, 16.5}, // the gantry
		{skitter, 9.5, 7.5}, {skitter, 8.5, 7.5}, {skitter, 23.5, 7.5}, {lantern, 24.5, 7.5}, // behind the doors MARROW opens
		{lantern, 29.5, 2.5}, {skitter, 26.5, 6.5}, // the shuttle bay
	},
	Supplies: []Pickup{
		{At: vec{9.5, 5.5, 0}}, {At: vec{12.5, 8.5, 0}}, {At: vec{19.5, 1.5, 0}},
		{At: vec{16.5, 10.5, 0}}, {At: vec{9.5, 13.5, 0}}, {At: vec{22.5, 19.5, 0}}, {At: vec{25.5, 19.5, 0}},
		{At: vec{28.5, 14.5, 0}, Item: PowerCell},
	},
	Logs: map[[2]int][][]string{{12, 20}: loadmasterLog},
}, {
	Name:    "DECK 5",
	Map:     deck5,
	Start:   vec{12.5, 23.5, 0},
	Mission: FindMarrow,
	Hello:   "DECK 5. Weapons locker ahead: the gold door",
	Cast: []Part{
		{skitter, 18.5, 24.5},                                               // where you came down
		{skitter, 12.5, 15.5}, {skitter, 20.5, 18.5}, {lantern, 15.5, 14.5}, // the atrium
		{warden, 2.5, 15.5}, {skitter, 7.5, 18.5}, {skitter, 3.5, 13.5}, // the reactor
		{warden, 28.5, 15.5}, {lantern, 29.5, 18.5}, {skitter, 24.5, 19.4}, // the crew quarters
		{lantern, 21.5, 8.5}, {skitter, 16.5, 8.5}, // the pump room
		{warden, 12.5, 2.5}, {lantern, 18.5, 1.5}, // the core
	},
	Supplies: []Pickup{
		{At: vec{22.5, 23.5, 0}, Item: RifleItem}, {At: vec{23.5, 24.5, 0}, Item: Rounds},
		{At: vec{10.5, 19.5, 0}, Item: Rounds}, {At: vec{21.5, 14.5, 0}},
		{At: vec{7.5, 14.5, 0}, Item: Grenades}, {At: vec{1.5, 19.5, 0}, Item: Rounds},
		{At: vec{30.5, 13.5, 0}, Item: Rounds}, {At: vec{27.5, 18.5, 0}, Item: Grenades},
		{At: vec{8.5, 6.5, 0}, Item: Rounds}, {At: vec{23.5, 10.5, 0}, Item: Grenades},
		{At: vec{11.5, 3.5, 0}, Item: Rounds}, {At: vec{19.5, 3.5, 0}, Item: Grenades},
	},
	Logs: map[[2]int][][]string{{13, 26}: pilotLog, {2, 12}: engineerLog, {25, 12}: captainLog},
}, {
	Name:    "DECK 6",
	Map:     deck6,
	Start:   vec{16.5, 18.5, 0},
	Angle:   -math.Pi / 2,
	Mission: Nests,
	Hello:   "DECK 6. Something is hatching",
	Folds:   true,
	Cast: []Part{
		{nest, 15.5, 7.5}, {skitter, 13.5, 11.5}, {lantern, 18.5, 9.5}, // the ridge
		{nest, 2.5, 12.5}, {skitter, 6.5, 6.5}, {lantern, 2.5, 5.5}, {skitter, 7.5, 13.5}, // the west store
		{nest, 29.5, 6.5}, {warden, 26.5, 12.5}, {lantern, 29.5, 13.5}, {skitter, 24.5, 5.5}, // the east store
	},
	Supplies: []Pickup{
		{At: vec{18.5, 18.5, 0}, Item: RifleItem}, {At: vec{13.5, 19.5, 0}, Item: Grenades}, {At: vec{19.5, 16.5, 0}, Item: Rounds},
		{At: vec{12.5, 14.5, 0}}, {At: vec{19.5, 5.5, 0}, Item: Rounds},
		{At: vec{5.5, 14.5, 0}, Item: Rounds}, {At: vec{1.5, 7.5, 0}, Item: Grenades}, {At: vec{8.5, 5.5, 0}},
		{At: vec{30.5, 11.5, 0}, Item: Rounds}, {At: vec{23.5, 13.5, 0}, Item: Grenades}, {At: vec{30.5, 5.5, 0}},
	},
	Logs: map[[2]int][][]string{{26, 15}: navigatorLog},
}, {
	Name:    "DECK 7",
	Map:     deck7,
	Start:   vec{15.5, 19.5, 0},
	Angle:   -math.Pi / 2,
	Mission: Bridge,
	Hello:   "DECK 7. The bridge is north",
	Folds:   true,
	Cast: []Part{
		{skitter, 11.5, 16.5}, {skitter, 20.5, 15.5}, {lantern, 13.5, 15.5}, // the landing
		{warden, 5.5, 15.5}, {skitter, 7.5, 17.5}, // the cabins
		{lantern, 27.5, 16.5}, {skitter, 24.5, 17.5}, {lantern, 28.5, 15.5},
		{shepherd, 15.5, 8.5},
	},
	Supplies: []Pickup{
		{At: vec{11.5, 20.5, 0}, Item: Rounds}, {At: vec{20.5, 20.5, 0}, Item: Grenades},
		{At: vec{3.5, 15.5, 0}, Item: Grenades}, {At: vec{3.5, 16.5, 0}, Item: Rounds}, {At: vec{29.5, 17.5, 0}, Item: Rounds}, {At: vec{28.5, 17.5, 0}},
		{At: vec{1.5, 4.5, 0}, Item: Rounds}, {At: vec{30.5, 4.5, 0}, Item: Grenades},
		{At: vec{1.5, 12.5, 0}, Item: Grenades}, {At: vec{30.5, 12.5, 0}, Item: Rounds}, {At: vec{15.5, 4.5, 0}},
	},
	Logs: map[[2]int][][]string{{4, 18}: lastLog},
}}

var deck6 = []string{
	"################################",
	"##############zzzz##############",
	"##############zzzz##############",
	"##############xxxx##############",
	"###############X################",
	"#ffffffff###ffffffff###ffffffff#",
	"#ffffffff###iiiiiiii###ffffffff#",
	"#ff##ffff###jjjjjjjj###ffff##ff#",
	"#ff##ffff###iiiiiiii###ffff##ff#",
	"tffffffffDccffffffffccDfffffffft",
	"#ffffffff###ff####ff###ffffffff#",
	"#ff##ffff###ffS##Sff###ffff##ff#",
	"#ff##ffff###ff####ff###ffff##ff#",
	"#ffffffff###ffffffff###ffffffff#",
	"#ffffffff###ffffffff###ffffffff#",
	"####n###########D#########I#####",
	"####v########aaaaaaa############",
	"####vvvvvvvvnaaaaaaaT###########",
	"#############aaaaaaa############",
	"#############aaaaaaa############",
	"################################",
}

var deck7 = []string{
	"################################",
	"##############zzz###############",
	"##############zzz###############",
	"#OOOOOOOO######X######OOOOOOOOO#",
	"#yyyyyyyyyyyyyyyyyyyyyyyyyyyyyy#",
	"yyyyyy##yyyyyyyyyyyyyyyy##yyyyyy",
	"yyyyyy##yyyyyyyyyyyyyyyy##yyyyyy",
	"OyyyyyyyyyyyyYYYYYYyyyyyyyyyyyyO",
	"SyyyyyyyyyyyyYYYYYYyyyyyyyyyyyyS",
	"OyyyyyyyyyyyyYYYYYYyyyyyyyyyyyyO",
	"yyyyyy##yyyyyyyyyyyyyyyy##yyyyyy",
	"yyyyyy##yyyyyyyyyyyyyyyy##yyyyyy",
	"#yyyyyyyyyyyyyyyyyyyyyyyyyyyyyy#",
	"#####n#########D#########n######",
	"#####n#########c#########n######",
	"###qqqqqq#cccccccccccc#qqqqqqq##",
	"###qqqqqqDccccccccccccDqqqqqqq##",
	"###qqqqqq#cccc####cccc#qqqqqqq##",
	"####I#####aaaaaaaaaaaaT#########",
	"##########aaaaaaaaaaaaS#########",
	"##########aaaaaaaaaaaa##########",
	"################################",
}

var deck5 = []string{
	"#############W###Z##############",
	"###########mmmmmmmmm############",
	"###########mmmmmmmmm############",
	"###########mmmmmmmmm############",
	"###############u################",
	"###############u################",
	"########wwwwwwwwwwwwwwww########",
	"########ww##wwwwwwww##ww########",
	"########wwwwwwwwwwwwwwwwS#######",
	"########ww##wwwwwwww##ww########",
	"########wwwwwwwwwwwwwwww########",
	"########v#####888######v########",
	"##I#####n#####777######n#I######",
	"#oooooooo#####666######qqqqqqqq#",
	"#oooooooo#dddddddddddd#qqqqqqqq#",
	"#oooRRooo#dddddddddddd#qqq#qqqq#",
	"#oooRRoooDddd#dddd#dddDqqq#qqqq#",
	"#oooRRooo#dddddddddddd#qqq#qqqq#",
	"#oooooooo#dddddddddddd#qqqqqqqq#",
	"#oooooooo#dddddddddddd#qqqqqqqq#",
	"####V#######T##D###S########V###",
	"###############c################",
	"###########eeeeeeeee############",
	"###########eeeeeeeeeAccc########",
	"###########eeeeeeeee#ccc########",
	"###########eeeeeeeee############",
	"#############I##################",
	"################################",
}
