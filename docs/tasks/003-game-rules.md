# 003 Pure game rules

Tasks: Port the existing `src/game` rules to Go domain types and pure functions in `backend/internal/game` for game state, descriptions, voting, tie-breaks, elimination, and end conditions according to `docs/PRD.md`. Keep Go as the sole authoritative game-rules implementation; retire the TypeScript rules after Go parity is covered. Random turn order and random choices for word assignment/final tie resolution must be supplied as inputs; game rules must not use randomness or global state directly.

Depends on: 001, 002.

Role and win behavior: A game has eight actors: four civilians and four spies. Once received votes guarantee the main player is the unique highest-vote target, the game ends immediately without assigning a winning team, even if other votes are pending. Otherwise, civilians win when no spies remain; spies win when no civilians remain or when two actors remain and at least one is a spy.

Tie-break behavior: A tied highest vote triggers another description from the tied actors and another vote by the other living actors. If that vote is still tied, the tied actors describe a third time and the other living actors vote again. If the final vote is still tied, or no eligible voters remain, the server-supplied random choice eliminates exactly one actor from the tied-highest group.

Done when: Functions do not mutate their inputs; invalid-phase, self-vote, and invalid-target actions are explicitly rejected; every resolved vote eliminates exactly one actor; and Go unit tests cover randomized turn-order inputs, a unique highest vote, each tie-break step and its random fallback, early player elimination only when remaining votes cannot change the unique leader, immediate game end without a winner when the main player is eliminated as either role, civilians winning after all spies are eliminated, spies winning after all civilians are eliminated or when two actors remain with a spy, and the role-count validation.
