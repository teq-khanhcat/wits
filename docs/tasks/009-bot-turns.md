# 009 Bot turn orchestration

Tasks: Orchestrate bot descriptions and votes, including tie-break turns, in the Go backend through the interface in `backend/internal/ai`. Build a separate input for each bot from that bot's own word and public history, without including its assigned role; validate AI proposals against game rules before storing or publishing them. Process concurrent vote responses as they arrive and cancel outstanding bot vote requests when the received ballots guarantee that the main player is the unique highest-vote target. Keep each bot's voice and reasoning direction consistent throughout the game, without forcing bots to coordinate on one tie-break target.

Depends on: 005, 007.

Background execution: The executable runs one worker per session using the server lifecycle context. Persist the user action before scheduling, save accepted bot actions incrementally, expose consistent progress/errors for polling, and reject concurrent actions/retries. Cancel and await the old worker before starting a new game; cancel workers before closing storage on shutdown. Preserve the synchronous constructor for existing tests. Worker coordination is process-local; multiple backend replicas and automatic worker recovery after restart remain outside MVP.

Done when: No bot receives the player's secret, another bot's secret, or its own assigned role; invalid output does not change state; bot descriptions/votes use only its own word and allowed public history; provider/fake errors are reported clearly without exposing secrets and allow manual retry without skipping the turn or independently ending the game; certain player elimination cancels pending vote requests; and the server's random final tie-break remains the authoritative fallback.
