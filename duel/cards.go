package duel

// Card pool. All names and numbers are placeholders.

type Kind int

const (
	Unit Kind = iota
	Building
	Spell
	Trap
)

func (k Kind) String() string {
	return [...]string{"Unit", "Building", "Spell", "Trap"}[k]
}

type Effect int

const (
	NoEffect Effect = iota

	// spells: resolve once, then go to the graveyard
	DrawNext2 // next turn, draw 2 extra cards
	Heal1000
	Burn800
	DestroyOpponentUnits
	DestroyAllUnits
	DestroyOpponentBuildings

	// traps: activated by their owner when the opponent attacks
	DestroyAttacker
	NegateAttack

	// buildings: apply while face-up in a building zone
	UnitATK200
	UnitDEF300
	Regen300
)

type CardDef struct {
	Name     string
	Kind     Kind
	Cost     int // actions it takes to play from the hand
	ATK, DEF int // units only
	Effect   Effect
	Text     string
}

var (
	GearRat         = &CardDef{Name: "Gear Rat", Kind: Unit, Cost: 1, ATK: 800, DEF: 600, Text: "A clockwork rat that scurries through the walls."}
	IronSquire      = &CardDef{Name: "Iron Squire", Kind: Unit, Cost: 1, ATK: 1200, DEF: 1400, Text: "Dreams of knighthood, polishes armor in the meantime."}
	NightOwlScout   = &CardDef{Name: "Night Owl Scout", Kind: Unit, Cost: 1, ATK: 1300, DEF: 900, Text: "Sees everything, says nothing."}
	EmberHound      = &CardDef{Name: "Ember Hound", Kind: Unit, Cost: 1, ATK: 1600, DEF: 1000, Text: "Leaves scorched pawprints."}
	MossGolem       = &CardDef{Name: "Moss Golem", Kind: Unit, Cost: 1, ATK: 1000, DEF: 2000, Text: "Slow, patient, very hard to move."}
	StormLancer     = &CardDef{Name: "Storm Lancer", Kind: Unit, Cost: 1, ATK: 1800, DEF: 1200, Text: "Charges with the thunder."}
	CrimsonKnight   = &CardDef{Name: "Crimson Knight", Kind: Unit, Cost: 2, ATK: 2200, DEF: 1600, Text: "Wears its armor like a grudge."}
	ThunderWyvern   = &CardDef{Name: "Thunder Wyvern", Kind: Unit, Cost: 2, ATK: 2400, DEF: 1800, Text: "Rides the storm front."}
	AncientColossus = &CardDef{Name: "Ancient Colossus", Kind: Unit, Cost: 2, ATK: 2700, DEF: 2500, Text: "Older than the mountains it sleeps under."}
	VoidDragon      = &CardDef{Name: "Void Dragon", Kind: Unit, Cost: 2, ATK: 3000, DEF: 2500, Text: "Where it flies, the stars go out."}

	Barracks   = &CardDef{Name: "Barracks", Kind: Building, Cost: 1, Effect: UnitATK200, Text: "Your units gain 200 ATK."}
	Watchtower = &CardDef{Name: "Watchtower", Kind: Building, Cost: 1, Effect: UnitDEF300, Text: "Your units gain 300 DEF."}
	Shrine     = &CardDef{Name: "Shrine", Kind: Building, Cost: 1, Effect: Regen300, Text: "At the start of your turn, repair your Headquarters by 300."}

	// Headquarters is not in any deck: each player starts with one in the middle building zone.
	Headquarters = &CardDef{Name: "Headquarters", Kind: Building, Text: "Your base. It takes all damage dealt to you; if it falls, you lose. Can't be destroyed by card effects."}

	SecondWind  = &CardDef{Name: "Second Wind", Kind: Spell, Cost: 1, Effect: Heal1000, Text: "Repair your Headquarters by 1000."}
	Fireball    = &CardDef{Name: "Fireball", Kind: Spell, Cost: 1, Effect: Burn800, Text: "Deal 800 damage to your opponent's Headquarters."}
	Insight     = &CardDef{Name: "Insight", Kind: Spell, Cost: 1, Effect: DrawNext2, Text: "Next turn, draw 2 extra cards."}
	Thunderclap = &CardDef{Name: "Thunderclap", Kind: Spell, Cost: 2, Effect: DestroyOpponentUnits, Text: "Destroy all units your opponent controls."}
	Cataclysm   = &CardDef{Name: "Cataclysm", Kind: Spell, Cost: 2, Effect: DestroyAllUnits, Text: "Destroy all units on the field."}
	Earthquake  = &CardDef{Name: "Earthquake", Kind: Spell, Cost: 2, Effect: DestroyOpponentBuildings, Text: "Destroy all buildings your opponent controls, except Headquarters."}

	SpikePit    = &CardDef{Name: "Spike Pit", Kind: Trap, Cost: 1, Effect: DestroyAttacker, Text: "When your opponent attacks: destroy one attacking unit."}
	SmokeScreen = &CardDef{Name: "Smoke Screen", Kind: Trap, Cost: 1, Effect: NegateAttack, Text: "When your opponent attacks: negate all of their attacks this turn."}
)

var starter = []struct {
	c *CardDef
	n int
}{
	{GearRat, 2}, {IronSquire, 2}, {NightOwlScout, 2}, {EmberHound, 2}, {MossGolem, 2}, {StormLancer, 2},
	{CrimsonKnight, 2}, {ThunderWyvern, 2}, {AncientColossus, 1}, {VoidDragon, 1},
	{Barracks, 2}, {Watchtower, 1}, {Shrine, 2},
	{SecondWind, 1}, {Fireball, 1}, {Insight, 1}, {Thunderclap, 1}, {Cataclysm, 1}, {Earthquake, 1},
	{SpikePit, 2}, {SmokeScreen, 1},
}

// StarterDeck returns a fresh, unshuffled 32-card deck.
func StarterDeck() []*CardDef {
	var deck []*CardDef
	for _, e := range starter {
		for i := 0; i < e.n; i++ {
			deck = append(deck, e.c)
		}
	}
	return deck
}
