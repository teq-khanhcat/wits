# 005 AI interface and test double

Tasks: Define a shared Go interface in `backend/internal/ai` for bot descriptions and votes, and create a controllable fake for tests. Each bot input may contain only that bot's word and the public history needed for its current action (including published descriptions and votes), never its assigned role, the full internal game state, or another actor's secret. Bot voice and reasoning direction must remain consistent within a game; bots need not coordinate their votes.

Depends on: 001, 002.

Done when: Go use cases can replace real AI with the fake without network calls or an API key; the input type does not accept the full internal game state; and provider errors are explicit, cause no successful state transition, and follow the manual-retry path without silently skipping a bot turn or ending the game.
