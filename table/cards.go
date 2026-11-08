package table

// Card pool: the templates you can put on the table. All names and numbers are placeholders.

// Archetypes, like genres: every card can belong to one. They are labels; nothing enforces them.
const (
	ArchetypeI  = "I"
	ArchetypeII = "II"
)

// Archetypes lists every archetype, in the order the deck editor shows them.
var Archetypes = []string{ArchetypeI, ArchetypeII}

// Neutral is the archetype of a card with none.
const Neutral = "Neutral"

// ArchetypeName is c's archetype, or Neutral.
func (c *Card) ArchetypeName() string {
	if c.Archetype == "" {
		return Neutral
	}
	return c.Archetype
}

// Make returns a fresh copy of a template.
func Make(tmpl *Card) *Card {
	c := *tmpl
	return &c
}

var (
	Soldier       = &Card{Name: "Soldier", Kind: Unit, Archetype: ArchetypeI, Cost: 1, MaxTokens: 1, ATK: 5, HP: 5}
	Knight        = &Card{Name: "Knight", Kind: Unit, Archetype: ArchetypeI, Cost: 2, MaxTokens: 1, ATK: 10, HP: 10}
	Shieldbearer  = &Card{Name: "Shieldbearer", Kind: Unit, Archetype: ArchetypeI, Cost: 1, MaxTokens: 1, ATK: 0, HP: 10}
	Sentinel      = &Card{Name: "Sentinel", Kind: Unit, Archetype: ArchetypeI, Cost: 2, MaxTokens: 1, ATK: 5, HP: 15}
	Wilfork       = &Card{Name: "Wilfork", Kind: Unit, Archetype: ArchetypeI, Cost: 2, MaxTokens: 1, ATK: 0, HP: 20}
	Sparkling     = &Card{Name: "Sparkling", Kind: Unit, Archetype: ArchetypeI, Cost: 1, MaxTokens: 1, ATK: 3, HP: 3, Text: "Once per game: consume 3 max tokens, and this unit gains +9 ATK and +9 HP for good."}
	Recruit       = &Card{Name: "Recruit", Kind: Unit, Archetype: ArchetypeI, ATK: 0, HP: 1}
	Scout         = &Card{Name: "Scout", Kind: Unit, Archetype: ArchetypeII, Cost: 1, MaxTokens: 1, ATK: 3, HP: 3, Text: "When summoned: draw a card."}
	Quartermaster = &Card{Name: "Quartermaster", Kind: Unit, Archetype: ArchetypeII, Cost: 1, MaxTokens: 1, ATK: 3, HP: 3, Text: "When summoned: gain 3 tokens."}
	Raider        = &Card{Name: "Raider", Kind: Unit, Archetype: ArchetypeII, Cost: 1, MaxTokens: 1, ATK: 3, HP: 3, Text: "Can attack the Headquarters even while your opponent has units."}
	Medic         = &Card{Name: "Medic", Kind: Unit, Archetype: ArchetypeII, Cost: 1, MaxTokens: 1, ATK: 3, HP: 3, Text: "At the start of your turn, repair one of your units or buildings by 3."}
	Survivor      = &Card{Name: "Survivor", Kind: Unit, Archetype: ArchetypeII, Cost: 1, MaxTokens: 1, ATK: 3, HP: 3, Text: "When destroyed: return it to your hand."}
	Conduit       = &Card{Name: "Conduit", Kind: Unit, Archetype: ArchetypeII, Cost: 1, MaxTokens: 1, ATK: 3, HP: 3, Text: "Spend a charge from one of your buildings: this unit gains +3 ATK and +3 HP until end of turn."}
	Stormwarden   = &Card{Name: "Stormwarden", Kind: Unit, Archetype: ArchetypeI, Cost: 3, MaxTokens: 1, ATK: 5, HP: 15, Text: "Consume 1 token: give one of your units +5 HP for good."}

	Headquarters = &Card{Name: "Headquarters", Kind: Building, HP: StartHQ, Text: "Your base. It takes all damage dealt to you; if it falls, you lose."}
	Barracks     = &Card{Name: "Barracks", Kind: Building, Cost: 1, HP: 10, Text: "Your units gain 2 ATK."}
	Watchtower   = &Card{Name: "Watchtower", Kind: Building, Cost: 1, HP: 10, Text: "Your units gain 3 HP."}
	Depot        = &Card{Name: "Depot", Kind: Building, Archetype: ArchetypeII, Cost: 1, HP: 10, Text: "Gains a charge whenever you summon an archetype II unit. Spend a charge: draw a card."}
	Shrine       = &Card{Name: "Shrine", Kind: Building, Cost: 1, HP: 10, Text: "At the start of your turn, repair your Headquarters by 3."}

	SecondWind = &Card{Name: "Second Wind", Kind: Spell, Text: "Repair your Headquarters by 10."}
	Fireball   = &Card{Name: "Fireball", Kind: Spell, Text: "Deal 8 damage to your opponent's Headquarters."}
	Insight    = &Card{Name: "Insight", Kind: Spell, Text: "Next turn, draw 2 extra cards."}
	Sharpen    = &Card{Name: "Sharpen", Kind: Spell, Text: "Give one of your units +5 ATK for good."}
	Fortify    = &Card{Name: "Fortify", Kind: Spell, Text: "Give one of your units or buildings +5 HP for good."}

	SpikePit    = &Card{Name: "Spike Pit", Kind: Trap, Cost: 1, Text: "When your opponent attacks: destroy the attacking unit."}
	SmokeScreen = &Card{Name: "Smoke Screen", Kind: Trap, Cost: 1, Text: "When your opponent attacks: negate the attack. Their units can't attack for the rest of the turn."}
)

// starter is each player's deck.
var starter = []struct {
	c *Card
	n int
}{
	{Soldier, 6}, {Knight, 5}, {Shieldbearer, 1}, {Sentinel, 1}, {Wilfork, 1}, {Sparkling, 1},
	{Sharpen, 1}, {Fortify, 1},
}

// StarterDeck returns a fresh, unshuffled 17-card deck.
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
	Scout, Quartermaster, Raider, Medic, Survivor, Conduit,
	Headquarters, Barracks, Watchtower, Shrine, Depot,
	SecondWind, Fireball, Insight, Sharpen, Fortify,
	SpikePit, SmokeScreen,
}
