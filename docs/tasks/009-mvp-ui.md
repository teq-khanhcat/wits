# 009 MVP game UI

Tasks: Build the UI flow described in `docs/UI.md`: enter a name and start, wait in the lobby, describe the word, vote, and view the result. The Next.js UI calls the Go JSON HTTP API, only displays server projections and submits player intents, and does not calculate rules or results.

Depends on: 007, 008.

Done when: The full MVP game flow can be completed through the UI; server states and errors are displayed appropriately; bot secrets are absent from props, HTML, and the client bundle; and the UI follows the differences specified in `docs/UI.md`.
