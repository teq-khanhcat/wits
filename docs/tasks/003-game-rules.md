# 003 Pure game rules

Tasks: Define domain types and pure functions in `src/game` for game state, descriptions, voting, elimination, and end conditions according to the finalized decisions. Accept random choices as inputs rather than using randomness or global state in game rules.

Depends on: 002.

Done when: Functions do not mutate their inputs; actions in the wrong phase are explicitly rejected; and unit tests cover valid state transitions, a unique highest vote, ties, and the finalized win conditions.
