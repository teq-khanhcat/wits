# 004 Word pairs and secret distribution

Tasks: Add a source of word pairs according to the product decision and server-side logic to select a pair and assign one spy and the appropriate word to each actor. Keep random selection outside pure game-rule functions so tests are deterministic.

Depends on: 002, 003.

Done when: A game has exactly one spy and words are assigned according to the selected pair; missing word data produces a clear error; and secrets are not included in public data or client projections.
