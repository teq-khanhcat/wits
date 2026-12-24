# 006 Go sessions and PostgreSQL game state

Tasks: Implement Go use cases and PostgreSQL-backed game-state storage using `pgx`, with schema migrations managed by `goose`. Set up current-player identification according to the decision in task 002. Create a use case that starts a game with one player and exactly seven bots; keep secrets separate from public projections.

Depends on: 002, 003, 004.

Done when: A client cannot choose an identity to access another player's view or write game state; Go tests verify the correct number of actors is created and state is read through a valid server-controlled session context; and PostgreSQL persistence follows the finalized MVP scope.
