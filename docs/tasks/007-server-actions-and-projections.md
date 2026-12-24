# 007 Server actions and projections

Tasks: Create server entry points for retrieving a view, submitting descriptions (including tie-break descriptions), and voting. Validate payloads, session permissions, turns, active targets, and phases before invoking game rules; reject self-votes and invalid/incomplete actions without advancing state. Create player-specific projections instead of returning source state. Reveal every actor's role and secret word only in the completed-game result.

Depends on: 003, 004, 005, 006.

Done when: Invalid, repeated, self-vote, or wrong-phase actions are explicitly rejected without changing state; the player projection includes only that player's secret, public history, and available actions; tie-break state transitions follow the finalized rules; and bot words/roles are absent from every client response until the game ends, when the result reveals them.
