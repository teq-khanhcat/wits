# 004 Word pairs and secret distribution

Tasks: Add the static, themed Vietnamese word-pair dataset at `backend/internal/game/word-pairs.json` (about 50 pairs) and a Go source interface for selecting from it. Each pair has an ID, topic, and two common, non-sensitive, distinguishable near-synonyms of the same part of speech. The AI-generated draft must be reviewed by the product owner before it is committed. At game creation, select a pair and which word the spy receives at random; do not reuse a pair in the same session while unused pairs remain. Do not generate pairs with AI at runtime. Keep random selection outside pure game-rule functions so tests are deterministic.

Depends on: 002, 003.

Done when: A game has exactly one spy and all actors receive the correct word from the selected pair; selection is deterministic in tests and avoids repeats within a session while alternatives remain; validation rejects an empty dataset, duplicate IDs, identical pair words, and duplicate pairs (test/build fail); invalid or unavailable data returns a clear runtime error and creates no game; and secrets are absent from public data and client projections until the end-of-game result.
