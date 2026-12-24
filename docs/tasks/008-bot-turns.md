# 008 Bot turn orchestration

Tasks: Orchestrate bot descriptions and votes, including tie-break turns, in the Go backend through the interface in `backend/internal/ai`. Build a separate input for each bot from that bot's own role/secret and public history; validate AI proposals against game rules before storing or publishing them. Keep each bot's voice and reasoning direction consistent throughout the game, without forcing bots to coordinate on one tie-break target.

Depends on: 005, 007.

Done when: No bot receives the player's secret or another bot's secret; invalid output does not change state; bot descriptions/votes use only allowed public history; provider/fake errors are reported clearly without exposing secrets and allow manual retry without skipping the turn or ending the game; and the server's random final tie-break remains the authoritative fallback.
