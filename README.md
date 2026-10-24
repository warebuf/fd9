# fd9 · Duel

A bare-bones card duel in Go ([Ebitengine](https://ebitengine.org)) where both players move at the same time. You play both sides on one screen.

    go run .

- `duel/`: the rules engine (no UI). `cards.go` is the card pool and starter deck. **All names and numbers are placeholders.**
- `main.go`: the board, drawn with Ebitengine.

## Rules

Each side has three rows of 5 slots: **units** (fight), **buildings** (stay out with an ongoing effect), and **spells** (spells and set traps).

- No life points: each player starts with a **Headquarters** (40 HP) in the middle building slot. It takes all damage dealt to you, can be repaired up to 40, and can't be destroyed by card effects.
- 21-card deck: 6 Soldiers (1 cost, 5 ATK / 5 HP), 5 Knights (2 cost, 10 ATK / 10 HP), 1 Shieldbearer (1 cost, 0 ATK / 10 HP), 1 Sentinel (2 cost, 5 ATK / 15 HP), 1 Bulwark (2 cost, 0 ATK / 20 HP), 2 Batteries (2 cost, 10 HP, a building that gains a charge every battle phase; spend a charge while planning for an extra action), 1 Lightning Rod (free, 5 HP, a building that just gains a charge every battle phase), 1 Library (1 cost, 10 HP, a building with 2 uses; while planning, use it to draw the top spell of your deck, and it goes to the graveyard once used up), 1 Sharpen and 1 Fortify (free spells that give one of your units +5 ATK or +5 HP for good), 1 Chain Lightning (a free spell, see below). Hands work like Balatro: every turn your leftover hand goes to the graveyard and you draw a **fresh 5 cards**. When your deck runs out, your graveyard (played and destroyed cards included) is shuffled back in as a new deck.
- A turn has two phases:
  1. **Plan.** Both hands are played at once. Each player gets **2 actions**; playing a card from your hand costs its **Cost** in actions (summon a unit, build, cast, or set a spell/trap). Free: casting a spell you set on an earlier turn and changing a unit's position. Nothing takes effect until the plan ends.
  2. **Battle.** New cards land, positions change, then cast spells resolve. Then the first player gets **priority**. Whoever has priority may declare an attack with one unit, cast a spell (from hand, paid with the actions left over from planning, or one set on an earlier turn), activate a trap against an attack, or pass. Whatever they do goes on a **stack** without resolving yet, and the opponent gets priority to respond:
     - Respond with a spell or trap: it goes on top of the stack, and the other player may respond to that in turn.
     - Respond with an attack: everything on the stack resolves first (top first), then the new attack is declared, and the other player may respond to it.
     - Let it resolve: the stack resolves top first, and you keep priority.
     - With nothing on the stack, passing hands priority over. The battle ends when both players pass in a row. A player with nothing they can do passes automatically. **Who goes first alternates each turn** (Player 1 on odd turns), for spells and moves alike.
- Attack-position units can attack, including ones summoned this turn, once per turn, unless they changed position this turn. Attacks target an enemy unit (including one that just arrived), or, if they have no units, any enemy building, Headquarters included.
- Units have **ATK** (how much damage they deal) and **HP** (how much they can take). When a unit attacks another, it deals its ATK to the target, which doesn't strike back. A unit is destroyed once the damage on it this turn reaches its HP; damage wears off at the end of the turn, so several attacks can gang up on one unit. Damage dealt to units never carries over to the Headquarters. Position only decides whether a unit can attack.
- Buildings have **HP**. A building attacked by a unit takes its ATK, doesn't strike back, and keeps the damage (only the Headquarters can be repaired); at 0 HP it is destroyed.
- Sharpen and Fortify target one of your units when you cast them, including one summoned this turn. If the unit is gone by the time the spell resolves, it does nothing.
- Chain Lightning can only be cast in battle. It deals 10 damage to an enemy unit. If that's more than the unit can take, the rest can chain to another enemy unit: when it resolves, the caster picks the next target (or lets it fizzle), and the hop goes on the stack, so the opponent may respond before it lands. A hop can chain again.
- Traps set before this turn can be activated in response to an opponent's attack on the stack. Spike Pit destroys the attacker; Smoke Screen negates the attack, and the opponent's units can't attack for the rest of the turn.
- You lose when your Headquarters falls. If both fall at once, it's a draw.

## Controls

Click a card in either hand or on either field, then use the buttons on the right. When you have priority in battle, select a unit, press Attack, then click the target. The stack is listed on the right, top first. Casting Sharpen or Fortify works the same way: press Cast, then click one of your units. Space = the selected card's main action (the first button), Enter = end plan / pass / let the stack resolve, Esc = cancel.
