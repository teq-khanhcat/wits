# 003 Pure game rules

Tasks: Define Go domain types and pure functions in `backend/internal/game` for game state, descriptions, voting, elimination, and end conditions according to the finalized decisions. Accept random choices as inputs rather than using randomness or global state in game rules.

Depends on: 001, 002.

Done when: Functions do not mutate their inputs; actions in the wrong phase are explicitly rejected; and `go test` covers valid state transitions, a unique highest vote, ties, and the finalized win conditions.
