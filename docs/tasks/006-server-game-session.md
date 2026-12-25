# 006 Go sessions and PostgreSQL game state

Tasks: Implement Go use cases and PostgreSQL-backed game-state storage using `pgx`, with schema migrations managed by `goose`. Identify the current player with an anonymous server-issued `HttpOnly` cookie and support resuming the game after a page reload or connection loss within the same session; recovery after the session ends or a server restart is not required. Create a use case that starts a game with one player and exactly seven bots, using a validated word assignment from task 004 before persisting the game.

Depends on: 002, 003, 004.

Done when: A client cannot choose an identity to access another player's view or write game state; invalid or unavailable word-pair data returns a clear game-creation error and does not persist or start a game, verified by a Go integration test; Go tests verify the cookie-backed session context, correct actor count, and server-side state recovery within a session; PostgreSQL persistence follows the stated recovery scope without promising recovery after session end or server restart.
