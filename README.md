# fd9 · Duel

A bare-bones Yu-Gi-Oh-style card duel in Go ([Ebitengine](https://ebitengine.org)). You play both sides.

    go run .

- `duel/`: the rules engine (no UI). `cards.go` is the card pool and starter deck. **All names and numbers are placeholders.**
- `main.go`: the board, drawn with Ebitengine.

## Rules

Each side has three rows of 5 slots: **units** (fight), **buildings** (stay out with an ongoing effect), and **spells** (spells and set traps).

- 8000 LP, 32-card deck, 5-card opening hand. Player 1 skips the first draw and has no battle on turn 1. Hand limit 6.
- Turn: draw → Main 1 → Battle → Main 2 → next player.
- Once per turn, summon (face-up attack) or set (face-down defense) one unit. Level 5-6 needs 1 tribute, 7+ needs 2.
- Buildings go straight into a building slot (any number per turn).
- Spells can be cast from hand or set and cast later. Traps are set, and from the next turn on they can answer an opponent's attack.
- Battle works like Yu-Gi-Oh: ATK vs ATK destroys the weaker one and its controller takes the difference; ATK vs DEF destroys the defender only if ATK is higher, and the attacker's controller takes the difference if it's lower.
- You lose at 0 LP or when you have to draw from an empty deck.

## Controls

Click a card in the active player's hand or on their field, then use the buttons on the right. Space = next phase, Esc = cancel.
