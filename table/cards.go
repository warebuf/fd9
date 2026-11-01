package table

// Card pool: the templates you can put on the table. All names and numbers are placeholders.

// Make returns a fresh copy of a template.
func Make(tmpl *Card) *Card {
	c := *tmpl
	return &c
}

var (
	Soldier      = &Card{Name: "Soldier", Kind: Unit, Type: "Lightning", Cost: 1, MaxTokens: 1, ATK: 5, HP: 5}
	Knight       = &Card{Name: "Knight", Kind: Unit, Type: "Lightning", Cost: 2, MaxTokens: 1, ATK: 10, HP: 10}
	Shieldbearer = &Card{Name: "Shieldbearer", Kind: Unit, Type: "Lightning", Cost: 1, MaxTokens: 1, ATK: 0, HP: 10}
	Sentinel     = &Card{Name: "Sentinel", Kind: Unit, Type: "Lightning", Cost: 2, MaxTokens: 1, ATK: 5, HP: 15}
	Wilfork      = &Card{Name: "Wilfork", Kind: Unit, Type: "Lightning", Cost: 2, MaxTokens: 1, ATK: 0, HP: 20}
	Sparkling    = &Card{Name: "Sparkling", Kind: Unit, Type: "Lightning", Cost: 1, MaxTokens: 1, ATK: 3, HP: 3, Text: "Once per game: consume 3 max tokens, and this unit gains +9 ATK and +9 HP for good."}
	Recruit      = &Card{Name: "Recruit", Kind: Unit, Type: "Lightning", ATK: 0, HP: 1}
	Stormwarden  = &Card{Name: "Stormwarden", Kind: Unit, Type: "Lightning", Cost: 3, MaxTokens: 1, ATK: 5, HP: 15, Text: "Consume 1 token: give one of your units +5 HP for good."}

	Headquarters = &Card{Name: "Headquarters", Kind: Building, HP: StartHQ, Text: "Your base. It takes all damage dealt to you; if it falls, you lose."}
	Barracks     = &Card{Name: "Barracks", Kind: Building, Cost: 1, HP: 10, Text: "Your units gain 2 ATK."}
	Watchtower   = &Card{Name: "Watchtower", Kind: Building, Cost: 1, HP: 10, Text: "Your units gain 3 HP."}
	Shrine       = &Card{Name: "Shrine", Kind: Building, Cost: 1, HP: 10, Text: "At the start of your turn, repair your Headquarters by 3."}

	SecondWind  = &Card{Name: "Second Wind", Kind: Spell, Text: "Repair your Headquarters by 10."}
	Fireball    = &Card{Name: "Fireball", Kind: Spell, Text: "Deal 8 damage to your opponent's Headquarters."}
	Insight     = &Card{Name: "Insight", Kind: Spell, Text: "Next turn, draw 2 extra cards."}
	Thunderclap = &Card{Name: "Thunderclap", Kind: Spell, Text: "Destroy all units your opponent controls."}
	Cataclysm   = &Card{Name: "Cataclysm", Kind: Spell, Text: "Destroy all units on the field."}
	Sharpen     = &Card{Name: "Sharpen", Kind: Spell, Text: "Give one of your units +5 ATK for good."}
	Fortify     = &Card{Name: "Fortify", Kind: Spell, Text: "Give one of your units or buildings +5 HP for good."}
	Rally       = &Card{Name: "Rally", Kind: Spell, Cost: 1, Text: "Costs 5 max tokens. Summon three 0/1 Recruits."}
	Earthquake  = &Card{Name: "Earthquake", Kind: Spell, Text: "Destroy all buildings your opponent controls, except Headquarters."}

	SpikePit    = &Card{Name: "Spike Pit", Kind: Trap, Cost: 1, Text: "When your opponent attacks: destroy the attacking unit."}
	SmokeScreen = &Card{Name: "Smoke Screen", Kind: Trap, Cost: 1, Text: "When your opponent attacks: negate the attack. Their units can't attack for the rest of the turn."}
)

// starter is each player's deck.
var starter = []struct {
	c *Card
	n int
}{
	{Soldier, 6}, {Knight, 5}, {Shieldbearer, 1}, {Sentinel, 1}, {Wilfork, 1}, {Sparkling, 1},
	{Sharpen, 1}, {Fortify, 1}, {Rally, 1},
}

// StarterDeck returns a fresh, unshuffled 18-card deck.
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
	Soldier, Knight, Shieldbearer, Sentinel, Wilfork, Sparkling, Stormwarden, Recruit,
	Headquarters, Barracks, Watchtower, Shrine,
	SecondWind, Fireball, Insight, Thunderclap, Cataclysm, Sharpen, Fortify, Rally, Earthquake,
	SpikePit, SmokeScreen,
}
