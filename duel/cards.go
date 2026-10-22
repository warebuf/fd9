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
	Heal10
	Burn8
	DestroyOpponentUnits
	DestroyAllUnits
	DestroyOpponentBuildings
	UnitATK5 // targeted: one of your units, for good
	UnitDEF5 // targeted: one of your units, for good

	// traps: activated by their owner when the opponent attacks
	DestroyAttacker
	NegateAttack

	// buildings: apply while face-up in a building zone
	UnitATK2
	UnitDEF3
	Regen3
	StoreCharge // gains a charge every battle phase; spend one for an extra action
)

type CardDef struct {
	Name     string
	Kind     Kind
	Cost     int // actions it takes to play from the hand
	ATK, DEF int // units only
	HP       int // buildings only, except Headquarters (see StartHQ)
	Effect   Effect
	Text     string
}

// Targeted reports whether casting c needs one of your units as a target.
func (c *CardDef) Targeted() bool { return c.Effect == UnitATK5 || c.Effect == UnitDEF5 }

var (
	Soldier = &CardDef{Name: "Soldier", Kind: Unit, Cost: 1, ATK: 5, DEF: 5, Text: "Holds the line."}
	Knight  = &CardDef{Name: "Knight", Kind: Unit, Cost: 2, ATK: 10, DEF: 10, Text: "Breaks the line."}

	Barracks   = &CardDef{Name: "Barracks", Kind: Building, Cost: 1, HP: 10, Effect: UnitATK2, Text: "Your units gain 2 ATK."}
	Watchtower = &CardDef{Name: "Watchtower", Kind: Building, Cost: 1, HP: 10, Effect: UnitDEF3, Text: "Your units gain 3 DEF."}
	Shrine     = &CardDef{Name: "Shrine", Kind: Building, Cost: 1, HP: 10, Effect: Regen3, Text: "At the start of your turn, repair your Headquarters by 3."}
	Battery    = &CardDef{Name: "Battery", Kind: Building, Cost: 2, HP: 10, Effect: StoreCharge, Text: "Gains a charge every battle phase. While planning, spend a charge to gain an extra action."}

	// Headquarters is not in any deck: each player starts with one in the middle building zone.
	Headquarters = &CardDef{Name: "Headquarters", Kind: Building, Text: "Your base. It takes all damage dealt to you; if it falls, you lose. Can't be destroyed by card effects."}

	SecondWind  = &CardDef{Name: "Second Wind", Kind: Spell, Cost: 1, Effect: Heal10, Text: "Repair your Headquarters by 10."}
	Fireball    = &CardDef{Name: "Fireball", Kind: Spell, Cost: 1, Effect: Burn8, Text: "Deal 8 damage to your opponent's Headquarters."}
	Insight     = &CardDef{Name: "Insight", Kind: Spell, Cost: 1, Effect: DrawNext2, Text: "Next turn, draw 2 extra cards."}
	Thunderclap = &CardDef{Name: "Thunderclap", Kind: Spell, Cost: 2, Effect: DestroyOpponentUnits, Text: "Destroy all units your opponent controls."}
	Cataclysm   = &CardDef{Name: "Cataclysm", Kind: Spell, Cost: 2, Effect: DestroyAllUnits, Text: "Destroy all units on the field."}
	Sharpen     = &CardDef{Name: "Sharpen", Kind: Spell, Cost: 1, Effect: UnitATK5, Text: "Give one of your units +5 ATK for good."}
	Fortify     = &CardDef{Name: "Fortify", Kind: Spell, Cost: 1, Effect: UnitDEF5, Text: "Give one of your units +5 DEF for good: 5 more max HP, and 5 more HP now."}
	Earthquake  = &CardDef{Name: "Earthquake", Kind: Spell, Cost: 2, Effect: DestroyOpponentBuildings, Text: "Destroy all buildings your opponent controls, except Headquarters."}

	SpikePit    = &CardDef{Name: "Spike Pit", Kind: Trap, Cost: 1, Effect: DestroyAttacker, Text: "When your opponent attacks: destroy one attacking unit."}
	SmokeScreen = &CardDef{Name: "Smoke Screen", Kind: Trap, Cost: 1, Effect: NegateAttack, Text: "When your opponent attacks: negate all of their attacks this turn."}
)

var starter = []struct {
	c *CardDef
	n int
}{
	{Soldier, 6}, {Knight, 5}, {Battery, 2}, {Sharpen, 1}, {Fortify, 1},
}

// StarterDeck returns a fresh, unshuffled 15-card deck.
func StarterDeck() []*CardDef {
	var deck []*CardDef
	for _, e := range starter {
		for i := 0; i < e.n; i++ {
			deck = append(deck, e.c)
		}
	}
	return deck
}
