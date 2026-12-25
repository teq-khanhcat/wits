# 009 MVP game UI

Tasks: Build the UI flow described in `docs/UI.md`: enter a name and start, wait in the lobby, describe the word, vote, and view the result. The Next.js UI calls the Go JSON HTTP API, displays only server projections and submits player intents, and does not calculate rules or results. Support the finalized tie-break flow (tied actors describe again; other living actors vote again, up to a third description and vote), display the random-resolution outcome if a tie remains, and provide a manual retry action when an AI action fails.

Depends on: 007, 008.

Done when: The full MVP game flow can be completed through the UI with randomized turn order (the player may start), tie-breaks, manual AI retry, and end-game reveal of all roles/words; there is no automatic turn timeout or skip; server states and errors are displayed appropriately; no actor roles or bot secrets are present in props, HTML, or the client bundle before game end; and the UI follows the differences specified in `docs/UI.md`.
