# 005 AI interface and test double

Tasks: Define a shared interface in `src/ai` for bot descriptions and votes, and create a controllable fake/mock for tests. Each bot input may contain only that bot's role/secret and the public history needed for its current action (including published descriptions and votes), never the full internal game state or another actor's secret. Bot voice and reasoning direction must remain consistent within a game; bots need not coordinate their votes.

Depends on: 002.

Done when: Use cases can replace real AI with the fake without network calls or an API key; the input type does not accept the full internal game state; and provider errors are explicit, cause no successful state transition, and follow the manual-retry path without silently skipping a bot turn or ending the game.
