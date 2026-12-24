# 006 Server-side sessions and game state

Tasks: Set up current-player identification and server-side game-state storage according to the decision in task 002. Create a use case that starts a game with one player and exactly seven bots; keep secrets separate from publicly stored or returned data.

Depends on: 002, 003, 004.

Done when: A client cannot choose an identity to access another player's view or write game state; tests verify the correct number of actors is created and state is read through a valid session context; and the persistence choice matches the finalized MVP scope.
