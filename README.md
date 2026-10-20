# fd9 · Duel

A bare-bones card duel in Go ([Ebitengine](https://ebitengine.org)) where both players move at the same time. You play both sides on one screen, passing it between plans.

    go run .

- `duel/`: the rules engine (no UI). `cards.go` is the card pool and starter deck. **All names and numbers are placeholders.**
- `main.go`: the board, drawn with Ebitengine.

## Rules

Each side has three rows of 5 slots: **units** (fight), **buildings** (stay out with an ongoing effect), and **spells** (spells and set traps).

- No life points: each player starts with a **Headquarters** (8000 HP) in the middle building slot. It takes all damage dealt to you, can be repaired up to 8000, and can't be destroyed by card effects.
- 32-card deck. Hands work like Balatro: every turn your leftover hand goes to the graveyard and you draw a **fresh 5 cards**. When your deck runs out, your graveyard (played and destroyed cards included) is shuffled back in as a new deck.
- A turn has two phases:
  1. **Plan.** Player 1 plans in secret, then passes the screen to Player 2, who does the same. You get **2 actions**; playing a card from your hand costs its **Cost** in actions (summon or set a unit, build, cast, or set a spell/trap). Free: casting a spell you set on an earlier turn, changing a unit's position, flip summoning, and **declaring attacks**. Only units that were on the field before this turn can attack or change position, and a unit can't do both.
  2. **Battle.** Both plans are revealed: new cards land, positions change, then cast spells resolve (whose go first alternates each turn). Then each player with a ready trap sees the attacks coming at them and may activate traps. Finally **every attack resolves at the same time**, so two units can take each other out.
- Attacks target an enemy unit that was on the field before this turn, or the enemy Headquarters if they had no units. An attack on the Headquarters is **blocked** if the defender has any unit by the time it resolves, so a freshly summoned unit stops it. An attack on a unit that's gone by then does nothing.
- Combat: ATK vs ATK destroys the weaker one and its controller's Headquarters takes the difference; ATK vs DEF destroys the defender only if ATK is higher, and the attacker's Headquarters takes the difference if it's lower.
- Traps set before this turn can be activated by their owner when attacked. Spike Pit destroys one attacker; Smoke Screen cancels all of the opponent's attacks this turn.
- You lose when your Headquarters falls. If both fall at once, it's a draw.

## Controls

Click a card in your hand or on your field, then use the buttons on the right. To attack, select a unit, press Attack, then click the target. Space = ready / done, Esc = cancel. Between plans the board is hidden: hand over the screen and click to continue.
