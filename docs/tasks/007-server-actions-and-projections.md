# 007 Go HTTP API and projections

Tasks: Create Go `net/http` JSON API handlers for MVP actions such as retrieving a view, submitting a description, and voting. Validate payloads, permissions, turns, and phases before invoking game rules; create a player-specific projection instead of returning the source state.

Depends on: 003, 004, 005, 006.

Done when: Invalid or repeated actions are explicitly rejected without changing state; the Next.js client receives only the player's secret, public information, and available actions; and bot words/roles are absent from responses until the finalized reveal time.
