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
	Draw2
	Heal1000
	Burn800
	DestroyOpponentUnits
	DestroyAllUnits
	DestroyOpponentBuildings

	// traps: activated when the opponent declares an attack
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
	Level    int // units only
	ATK, DEF int // units only
	Effect   Effect
	Text     string
}

var (
	GearRat         = &CardDef{Name: "Gear Rat", Kind: Unit, Level: 2, ATK: 800, DEF: 600, Text: "A clockwork rat that scurries through the walls."}
	IronSquire      = &CardDef{Name: "Iron Squire", Kind: Unit, Level: 3, ATK: 1200, DEF: 1400, Text: "Dreams of knighthood, polishes armor in the meantime."}
	NightOwlScout   = &CardDef{Name: "Night Owl Scout", Kind: Unit, Level: 3, ATK: 1300, DEF: 900, Text: "Sees everything, says nothing."}
	EmberHound      = &CardDef{Name: "Ember Hound", Kind: Unit, Level: 4, ATK: 1600, DEF: 1000, Text: "Leaves scorched pawprints."}
	MossGolem       = &CardDef{Name: "Moss Golem", Kind: Unit, Level: 4, ATK: 1000, DEF: 2000, Text: "Slow, patient, very hard to move."}
	StormLancer     = &CardDef{Name: "Storm Lancer", Kind: Unit, Level: 4, ATK: 1800, DEF: 1200, Text: "Charges with the thunder."}
	CrimsonKnight   = &CardDef{Name: "Crimson Knight", Kind: Unit, Level: 5, ATK: 2200, DEF: 1600, Text: "Requires 1 tribute."}
	ThunderWyvern   = &CardDef{Name: "Thunder Wyvern", Kind: Unit, Level: 6, ATK: 2400, DEF: 1800, Text: "Requires 1 tribute."}
	AncientColossus = &CardDef{Name: "Ancient Colossus", Kind: Unit, Level: 7, ATK: 2700, DEF: 2500, Text: "Requires 2 tributes."}
	VoidDragon      = &CardDef{Name: "Void Dragon", Kind: Unit, Level: 8, ATK: 3000, DEF: 2500, Text: "Requires 2 tributes."}

	Barracks   = &CardDef{Name: "Barracks", Kind: Building, Effect: UnitATK200, Text: "Your units gain 200 ATK."}
	Watchtower = &CardDef{Name: "Watchtower", Kind: Building, Effect: UnitDEF300, Text: "Your units gain 300 DEF."}
	Shrine     = &CardDef{Name: "Shrine", Kind: Building, Effect: Regen300, Text: "At the start of your turn, gain 300 LP."}

	SecondWind  = &CardDef{Name: "Second Wind", Kind: Spell, Effect: Heal1000, Text: "Gain 1000 LP."}
	Fireball    = &CardDef{Name: "Fireball", Kind: Spell, Effect: Burn800, Text: "Deal 800 damage to your opponent."}
	Insight     = &CardDef{Name: "Insight", Kind: Spell, Effect: Draw2, Text: "Draw 2 cards."}
	Thunderclap = &CardDef{Name: "Thunderclap", Kind: Spell, Effect: DestroyOpponentUnits, Text: "Destroy all units your opponent controls."}
	Cataclysm   = &CardDef{Name: "Cataclysm", Kind: Spell, Effect: DestroyAllUnits, Text: "Destroy all units on the field."}
	Earthquake  = &CardDef{Name: "Earthquake", Kind: Spell, Effect: DestroyOpponentBuildings, Text: "Destroy all buildings your opponent controls."}

	SpikePit    = &CardDef{Name: "Spike Pit", Kind: Trap, Effect: DestroyAttacker, Text: "When your opponent declares an attack: destroy the attacking unit."}
	SmokeScreen = &CardDef{Name: "Smoke Screen", Kind: Trap, Effect: NegateAttack, Text: "When your opponent declares an attack: negate it and end the battle phase."}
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
