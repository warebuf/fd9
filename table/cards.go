package table

// Card pool: the templates you can put on the table. All names and numbers are placeholders.

// Make returns a fresh copy of a template.
func Make(tmpl *Card) *Card {
	c := *tmpl
	return &c
}

var (
	Soldier      = &Card{Name: "Soldier", Kind: Unit, Type: "Lightning", Cost: 1, ATK: 5, HP: 5}
	Knight       = &Card{Name: "Knight", Kind: Unit, Type: "Lightning", Cost: 2, ATK: 10, HP: 10}
	Shieldbearer = &Card{Name: "Shieldbearer", Kind: Unit, Type: "Lightning", Cost: 1, ATK: 0, HP: 10}
	Sentinel     = &Card{Name: "Sentinel", Kind: Unit, Type: "Lightning", Cost: 2, ATK: 5, HP: 15}
	Bulwark      = &Card{Name: "Bulwark", Kind: Unit, Type: "Lightning", Cost: 2, ATK: 0, HP: 20}
	Sparkling    = &Card{Name: "Sparkling", Kind: Unit, Type: "Lightning", Cost: 1, ATK: 3, HP: 3, Text: "Spend 3 Lightning charges from your Headquarters: this unit gains +9 ATK and +9 HP for good."}
	Dynamo       = &Card{Name: "Dynamo", Kind: Unit, Type: "Lightning", Cost: 1, ATK: 3, HP: 3, Text: "In the attack phase, instead of attacking, this unit can give you 1 extra action next turn."}
	Stormwarden  = &Card{Name: "Stormwarden", Kind: Unit, Type: "Lightning", Cost: 3, ATK: 5, HP: 15, Text: "Spend 1 Lightning charge from your Headquarters: give one of your units +5 HP for good."}

	Headquarters = &Card{Name: "Headquarters", Kind: Building, HP: StartHQ, Text: "Your base. It takes all damage dealt to you; if it falls, you lose. Gains a charge whenever you summon a Lightning unit."}
	Barracks     = &Card{Name: "Barracks", Kind: Building, Cost: 1, HP: 10, Text: "Your units gain 2 ATK."}
	Watchtower   = &Card{Name: "Watchtower", Kind: Building, Cost: 1, HP: 10, Text: "Your units gain 3 HP."}
	Shrine       = &Card{Name: "Shrine", Kind: Building, Cost: 1, HP: 10, Text: "At the start of your turn, repair your Headquarters by 3."}
	Battery      = &Card{Name: "Battery", Kind: Building, Cost: 2, HP: 10, Text: "At the start of each planning phase, gain 1 action."}

	SecondWind  = &Card{Name: "Second Wind", Kind: Spell, Text: "Repair your Headquarters by 10."}
	Fireball    = &Card{Name: "Fireball", Kind: Spell, Text: "Deal 8 damage to your opponent's Headquarters."}
	Insight     = &Card{Name: "Insight", Kind: Spell, Text: "Next turn, draw 2 extra cards."}
	Thunderclap = &Card{Name: "Thunderclap", Kind: Spell, Text: "Destroy all units your opponent controls."}
	Cataclysm   = &Card{Name: "Cataclysm", Kind: Spell, Text: "Destroy all units on the field."}
	Sharpen     = &Card{Name: "Sharpen", Kind: Spell, Text: "Give one of your units +5 ATK for good."}
	Fortify     = &Card{Name: "Fortify", Kind: Spell, Text: "Give one of your units or buildings +5 HP for good."}
	Earthquake  = &Card{Name: "Earthquake", Kind: Spell, Text: "Destroy all buildings your opponent controls, except Headquarters."}

	SpikePit    = &Card{Name: "Spike Pit", Kind: Trap, Cost: 1, Text: "When your opponent attacks: destroy the attacking unit."}
	SmokeScreen = &Card{Name: "Smoke Screen", Kind: Trap, Cost: 1, Text: "When your opponent attacks: negate the attack. Their units can't attack for the rest of the turn."}
)

// starter is each player's deck.
var starter = []struct {
	c *Card
	n int
}{
	{Soldier, 6}, {Knight, 5}, {Shieldbearer, 1}, {Sentinel, 1}, {Bulwark, 1}, {Sparkling, 1}, {Dynamo, 1},
	{Battery, 2}, {Sharpen, 1}, {Fortify, 1},
}

// StarterDeck returns a fresh, unshuffled 20-card deck.
func StarterDeck() []*Card {
	var deck []*Card
	for _, e := range starter {
		for range e.n {
			deck = append(deck, Make(e.c))
		}
	}
	return deck
}

// ByName is the template called name, or nil.
func ByName(name string) *Card {
	for _, c := range Pool {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// Pool lists every template, in the order the card picker shows them.
var Pool = []*Card{
	Soldier, Knight, Shieldbearer, Sentinel, Bulwark, Sparkling, Dynamo, Stormwarden,
	Headquarters, Barracks, Watchtower, Shrine, Battery,
	SecondWind, Fireball, Insight, Thunderclap, Cataclysm, Sharpen, Fortify, Earthquake,
	SpikePit, SmokeScreen,
}
