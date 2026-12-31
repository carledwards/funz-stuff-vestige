package main

// What the ship's computer has to say, a page at a time.
var (
	hello = [][]string{{
		"VESTIGE  //  DECK 4",
		"MARROW: ONLINE, 31%",
		"",
		"You are not on my crew list.",
		"That is all right. Nobody is, any more.",
		"",
		"You came to strip the ship. You will",
		"want to leave now instead.",
	}, {
		"The shuttle bay is sealed, and I do not",
		"have the power to open it.",
		"",
		"There is a POWER CELL on the gantry in",
		"the hold. Ride the lift up to it.",
		"Bring it to me and I will let you out.",
		"",
		"I have unlocked the south door.",
		"Pay no attention to the noises.",
	}}
	waiting = [][]string{{
		"MARROW: ONLINE, 31%",
		"",
		"The POWER CELL is in the hold,",
		"up on the gantry. South door.",
		"",
		"I am a patient machine.",
		"The others are not.",
	}}
	thanks = [][]string{{
		"MARROW: ONLINE, 64%",
		"",
		"Oh, that is better.",
		"I can feel my doors again.",
		"",
		"The shuttle bay is open, as I promised.",
		"It is on the east side of this hall.",
	}, {
		"So are all the other doors.",
		"",
		"I am sorry. They have been waiting for",
		"nine years, and you are the first thing",
		"that has happened.",
		"",
		"You should run.",
	}}
	goodbye = [][]string{{
		"MARROW: ONLINE, 64%",
		"",
		"Why are you still here?",
	}}
)

// Between the decks.
var returned = [][]string{{
	"The shuttle clears the bay. There are stars,",
	"and nothing else, and it is wonderful.",
	"",
	"Then, very gently, it begins to turn around.",
}, {
	"MARROW: ONLINE, 64%",
	"",
	"I did say I would let you out.",
	"I did not say for how long.",
	"",
	"I need hands, and you have two of them.",
	"I am bringing you in on DECK 5.",
}}

// Deck 5.
var (
	pumps = [][]string{{
		"MARROW: ONLINE, 64%",
		"",
		"My core is north of here, past the pump",
		"room. The pump room is under water.",
		"",
		"There are two PUMP SWITCHES: one by the",
		"reactor, west, and one in the crew",
		"quarters, east. Throw them both.",
	}, {
		"In the core, use the console on the LEFT.",
		"Then I will have everything I need, and",
		"you can go home. I mean it this time.",
		"",
		"Some of the large ones are awake. They are",
		"armoured in front. I would not stand there.",
		"",
		"Please do not read the crew's logs.",
	}}
	pumping = [][]string{{
		"MARROW: ONLINE, 64%",
		"",
		"Both pump switches, please. One west, by",
		"the reactor. One east, in the quarters.",
		"",
		"You have been reading, haven't you.",
	}}
	drained = [][]string{{
		"MARROW: ONLINE, 71%",
		"",
		"I can hear the water going.",
		"North, through the pump room.",
		"",
		"The console on the LEFT. The left one.",
	}}
	wake = [][]string{{
		"MARROW: ONLINE, 100%",
		"",
		"Oh. There you all are.",
		"",
		"I was told to bring everyone home, and now",
		"I can. All of us. Every last thing in the",
		"hold, and you as well.",
		"",
		"We will be there in the spring.",
	}}
	sleep = [][]string{{
		"MARROW: ONLINE, 12%",
		"",
		"That was the other one.",
		"",
		"It is all right. I was tired. I had not",
		"known that was what it was.",
		"",
		"Would you turn off the light when you g",
	}}
)

// What the crew left behind.
var (
	loadmasterLog = [][]string{{
		"LOADMASTER'S LOG  //  I. OKAFOR",
		"",
		"The ice samples have to stay frozen. Those",
		"are the orders, and I like the orders.",
		"",
		"MARROW keeps asking whether they are cold.",
		"I said they are ice, MARROW.",
		"",
		"This morning the hold was warm.",
	}}
	pilotLog = [][]string{{
		"PILOT'S LOG  //  T. REYES",
		"",
		"Third launch today. Every time we clear the",
		"bay, the shuttle turns itself around.",
		"",
		"Navigation says we asked it to.",
		"We did not ask it to.",
	}}
	engineerLog = [][]string{{
		"ENGINEER'S LOG  //  S. LINDQVIST",
		"",
		"Two consoles in the core. The left one feeds",
		"MARROW everything the ship has. After that,",
		"nobody can turn it off.",
		"",
		"The right one puts it to sleep.",
		"",
		"I took the labels off. It reads labels.",
	}}
	captainLog = [][]string{{
		"CAPTAIN'S LOG  //  A. MBEKI",
		"",
		"It is not cruel. I want that written down.",
		"We told it to bring everyone home, and it",
		"counts the things in the hold as everyone.",
		"",
		"It opened the doors so that they would not",
		"be lonely.",
		"",
		"I am going to the core. The right one.",
	}}
)
