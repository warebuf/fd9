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

// Type is a unit's type. Every unit is Lightning for now.
type Type int

const (
	NoType Type = iota
	Lightning
)

func (t Type) String() string { return [...]string{"", "Lightning"}[t] }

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
	UnitHP5  // targeted: one of your units, for good

	// traps: activated by their owner when the opponent attacks
	DestroyAttacker
	NegateAttack

	// buildings: apply while face-up in a building zone
	UnitATK2
	UnitHP3
	Regen3
	StoreCharge     // gains a charge every battle phase; spend one for an extra action
	LightningCharge // gains a charge whenever you summon a Lightning unit; nothing spends them yet
	DrawSpell       // has Uses; spend one to draw the top spell of your deck
)

type CardDef struct {
	Name   string
	Kind   Kind
	Type   Type // units only
	Cost   int  // actions it takes to play from the hand
	ATK    int  // units only
	HP     int  // units and buildings, except Headquarters (see StartHQ)
	Uses   int  // buildings with a limited number of uses
	Effect Effect
	Text   string
}

// Targeted reports whether casting c needs one of your units as a target.
func (c *CardDef) Targeted() bool { return c.Effect == UnitATK5 || c.Effect == UnitHP5 }

// Charging reports whether c gains a charge every battle phase.
func (c *CardDef) Charging() bool { return c.Effect == StoreCharge }

var (
	Soldier      = &CardDef{Name: "Soldier", Kind: Unit, Type: Lightning, Cost: 1, ATK: 5, HP: 5, Text: "Holds the line."}
	Knight       = &CardDef{Name: "Knight", Kind: Unit, Type: Lightning, Cost: 2, ATK: 10, HP: 10, Text: "Breaks the line."}
	Shieldbearer = &CardDef{Name: "Shieldbearer", Kind: Unit, Type: Lightning, Cost: 1, ATK: 0, HP: 10, Text: "Takes the hit."}
	Sentinel     = &CardDef{Name: "Sentinel", Kind: Unit, Type: Lightning, Cost: 2, ATK: 5, HP: 15, Text: "Stands watch."}
	Bulwark      = &CardDef{Name: "Bulwark", Kind: Unit, Type: Lightning, Cost: 2, ATK: 0, HP: 20, Text: "Nothing gets through."}

	Barracks   = &CardDef{Name: "Barracks", Kind: Building, Cost: 1, HP: 10, Effect: UnitATK2, Text: "Your units gain 2 ATK."}
	Watchtower = &CardDef{Name: "Watchtower", Kind: Building, Cost: 1, HP: 10, Effect: UnitHP3, Text: "Your units gain 3 HP."}
	Shrine     = &CardDef{Name: "Shrine", Kind: Building, Cost: 1, HP: 10, Effect: Regen3, Text: "At the start of your turn, repair your Headquarters by 3."}
	Library    = &CardDef{Name: "Library", Kind: Building, Cost: 1, HP: 10, Uses: 2, Effect: DrawSpell, Text: "2 uses. While planning, use it to draw the top spell of your deck. Once used up, it goes to the graveyard."}
	Battery    = &CardDef{Name: "Battery", Kind: Building, Cost: 2, HP: 10, Effect: StoreCharge, Text: "Gains a charge every battle phase. While planning, spend a charge to gain an extra action."}

	// Headquarters is not in any deck: each player starts with one in the middle building zone.
	Headquarters = &CardDef{Name: "Headquarters", Kind: Building, Effect: LightningCharge, Text: "Your base. It takes all damage dealt to you; if it falls, you lose. Can't be destroyed by card effects. Gains a charge whenever you summon a Lightning unit."}

	SecondWind  = &CardDef{Name: "Second Wind", Kind: Spell, Effect: Heal10, Text: "Repair your Headquarters by 10."}
	Fireball    = &CardDef{Name: "Fireball", Kind: Spell, Effect: Burn8, Text: "Deal 8 damage to your opponent's Headquarters."}
	Insight     = &CardDef{Name: "Insight", Kind: Spell, Effect: DrawNext2, Text: "Next turn, draw 2 extra cards."}
	Thunderclap = &CardDef{Name: "Thunderclap", Kind: Spell, Effect: DestroyOpponentUnits, Text: "Destroy all units your opponent controls."}
	Cataclysm   = &CardDef{Name: "Cataclysm", Kind: Spell, Effect: DestroyAllUnits, Text: "Destroy all units on the field."}
	Sharpen     = &CardDef{Name: "Sharpen", Kind: Spell, Effect: UnitATK5, Text: "Give one of your units +5 ATK for good."}
	Fortify     = &CardDef{Name: "Fortify", Kind: Spell, Effect: UnitHP5, Text: "Give one of your units +5 HP for good."}
	Earthquake  = &CardDef{Name: "Earthquake", Kind: Spell, Effect: DestroyOpponentBuildings, Text: "Destroy all buildings your opponent controls, except Headquarters."}

	SpikePit    = &CardDef{Name: "Spike Pit", Kind: Trap, Cost: 1, Effect: DestroyAttacker, Text: "When your opponent attacks: destroy the attacking unit."}
	SmokeScreen = &CardDef{Name: "Smoke Screen", Kind: Trap, Cost: 1, Effect: NegateAttack, Text: "When your opponent attacks: negate the attack. Their units can't attack for the rest of the turn."}
)

var starter = []struct {
	c *CardDef
	n int
}{
	{Soldier, 6}, {Knight, 5}, {Shieldbearer, 1}, {Sentinel, 1}, {Bulwark, 1}, {Battery, 2}, {Library, 1}, {Sharpen, 1}, {Fortify, 1},
}

// StarterDeck returns a fresh, unshuffled 19-card deck.
func StarterDeck() []*CardDef {
	var deck []*CardDef
	for _, e := range starter {
		for i := 0; i < e.n; i++ {
			deck = append(deck, e.c)
		}
	}
	return deck
}
