# 008 Bot turn orchestration

Tasks: Orchestrate bot descriptions and votes in the Go backend through the interface in `backend/internal/ai`. Build a separate input for each bot from that bot's secret and public information; validate AI proposals against game rules before storing or publishing them.

Depends on: 005, 007.

Done when: No bot receives the player's secret or another bot's secret; invalid output does not change state; and provider/fake errors follow the finalized error path and are reported clearly without exposing secrets.
