# 006 Server-side sessions and game state

Tasks: Identify the current player with an anonymous server-issued `HttpOnly` cookie and store authoritative game state on the server. Support resuming the game after a page reload or connection loss within the same session; recovery after the session ends or a server restart is not required. Create a use case that starts a game with one player and exactly seven bots; keep secrets separate from public data and returned projections.

Depends on: 002, 003, 004.

Done when: A client cannot choose an identity to access another player's view or write game state; tests verify the cookie-backed session context, correct actor count, and server-side state recovery within a session; and the storage choice meets the stated recovery scope without promising recovery after session end or server restart.
