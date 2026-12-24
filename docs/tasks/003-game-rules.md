# 003 Pure game rules

Tasks: Port the existing `src/game` rules to Go domain types and pure functions in `backend/internal/game` for game state, descriptions, voting, tie-breaks, elimination, and end conditions according to `docs/PRD.md`. Keep Go as the sole authoritative game-rules implementation; retire the TypeScript rules after Go parity is covered. Random turn order and random choices for word assignment/final tie resolution must be supplied as inputs; game rules must not use randomness or global state directly.

Depends on: 001, 002.

Tie-break behavior: A tied highest vote triggers another description from the tied actors and another vote by the other living actors. If that vote is still tied, the tied actors describe a third time and the other living actors vote again. If the final vote is still tied, or no eligible voters remain, the server-supplied random choice eliminates exactly one actor from the tied-highest group. After elimination, check civilian victory for eliminating the spy before checking whether a surviving spy is one of the last two actors.

Done when: Functions do not mutate their inputs; invalid-phase, self-vote, and invalid-target actions are explicitly rejected; every resolved vote eliminates exactly one actor; and Go unit tests cover randomized turn-order inputs, a unique highest vote, each tie-break step and its random fallback, spy elimination, and the spy-winning-at-two condition.
