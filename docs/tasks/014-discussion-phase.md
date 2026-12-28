# 014 Discussion phase

Tasks: Add a discussion phase between description and voting in normal (non tie-break) rounds, following [decision 002](../decisions/002-discussion-phase.md) and PRD rule 12.

- Game rules: add the `discussing` phase, public statements (round, speaker, suspect, text) and the pure transitions to submit a statement or let the human skip. Statements follow the round's description order, so the human speaks last.
- AI boundary: add a discussion call to `ai.Bot`, the Gemini adapter and the scripted fake. Bot input holds only the bot's own word and public history. Vote input includes statements; description input and prompt stay unchanged.
- Server: validate bot proposals (suspect, quote, length, secret word) before saving them one at a time; keep manual retry without changing state on failure; add the statement and skip endpoints and the projection fields.
- UI: show statements and the human's one-time statement form, reusing existing classes; add the discussion state to `docs/UI.md`.
- Bump the AI prompt version because the vote prompt changes. Keep the evaluator scenario set and rubric unchanged and do not run the live evaluator.

Out of scope: free chat, replies, discussion in tie-break rounds, new discussion evaluation scenarios, a playable runtime fake provider, and length or secret checks on human descriptions.

Depends on: 007, 008, 009, 010.

Done when:

- A normal round goes description → discussion → voting; a tie-break goes description → voting with no discussion call.
- Each living actor speaks at most once per round, in order, with the human last and able to skip; text over 150 characters is rejected.
- A bot statement with an invalid suspect, a quote that is not in that suspect's descriptions, or the bot's secret word is never saved or published.
- Bot input contains no role and no other actor's word; statements reach the provider only as data and never as instructions.
- A provider failure leaves the state unchanged and the same statement can be retried; earlier statements are kept.
- The scripted fake drives a full round including discussion without network access or an API key.
- Frontend `lint`, `typecheck`, `test`, `build` and backend `gofmt`, `go vet`, `go test` pass.
