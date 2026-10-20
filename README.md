# fd9 · Duel

A bare-bones card duel in Go ([Ebitengine](https://ebitengine.org)) where both players move at the same time. You play both sides on one screen.

    go run .

- `duel/`: the rules engine (no UI). `cards.go` is the card pool and starter deck. **All names and numbers are placeholders.**
- `main.go`: the board, drawn with Ebitengine.

## Rules

Each side has three rows of 5 slots: **units** (fight), **buildings** (stay out with an ongoing effect), and **spells** (spells and set traps).

- No life points: each player starts with a **Headquarters** (80 HP) in the middle building slot. It takes all damage dealt to you, can be repaired up to 80, and can't be destroyed by card effects.
- 15-card deck (for now just two units: 1-cost Soldier and 2-cost Knight). Hands work like Balatro: every turn your leftover hand goes to the graveyard and you draw a **fresh 5 cards**. When your deck runs out, your graveyard (played and destroyed cards included) is shuffled back in as a new deck.
- A turn has two phases:
  1. **Plan.** Both hands are played at once. Each player gets **2 actions**; playing a card from your hand costs its **Cost** in actions (summon or set a unit, build, cast, or set a spell/trap). Free: casting a spell you set on an earlier turn, changing a unit's position, and flip summoning. Nothing takes effect until the plan ends.
  2. **Battle.** New cards land, positions change, then cast spells resolve. Then each player gets an **attack turn**: the first player declares attacks, the defender may answer with traps, and the attacks resolve; then the other player attacks with whatever survived. **Who goes first alternates each turn** (Player 1 on odd turns), for spells and attacks alike.
- Only units that were on the field before this turn and didn't change position this turn can attack. Attacks target an enemy unit (including one that just arrived), or the enemy Headquarters if they have no units.
- Combat: ATK vs ATK destroys the weaker one and its controller's Headquarters takes the difference; ATK vs DEF destroys the defender only if ATK is higher, and the attacker's Headquarters takes the difference if it's lower.
- Traps set before this turn can be activated by their owner when attacked. Spike Pit destroys one attacker; Smoke Screen cancels all of the opponent's attacks this turn.
- You lose when your Headquarters falls. If both fall at once, it's a draw.

## Controls

Click a card in either hand or on either field, then use the buttons on the right. On an attack turn, select a unit, press Attack, then click the target. Space = end plan / done attacking / done answering, Esc = cancel.
