# 007 Go HTTP API and projections

Tasks: Create Go `net/http` JSON API handlers for retrieving a view, submitting descriptions (including tie-break descriptions), and voting. Validate payloads, cookie-backed session permissions, turns, active targets, and phases before invoking game rules; reject self-votes and invalid/incomplete actions without advancing state. Create player-specific projections instead of returning source state. Reveal every actor's role and secret word only in the completed-game result.

Depends on: 003, 004, 005, 006.

Done when: Invalid, repeated, self-vote, or wrong-phase actions are explicitly rejected without changing state; the Next.js client receives only the player's word, public history, and available actions, with no actor roles or bot words before game end; tie-break state transitions follow the finalized rules; Go projection/handler tests prove roles and bot words are absent from every client response before game end and the completed-game result reveals every actor's role and word.
