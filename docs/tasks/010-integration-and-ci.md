# 010 Integration tests and CI

Tasks: Add Go integration tests for game startup and word-pair validation/selection, private views, descriptions, voting and tie-breaks, results, session recovery, and AI errors/retry using the fake. Verify that CI runs the frontend `lint`, `typecheck`, `test`, and `build` checks plus backend `gofmt`, `go vet ./...`, and `go test ./...` specified in task 001.

Depends on: 003, 004, 005, 006, 007, 008, 009.

Done when: Tests prove that before game end the client receives no actor roles or bot secrets, and that the result reveals all roles/words; each bot receives only its own word and public history, not its assigned role; invalid actions and AI failures do not change state; word-pair validation, session recovery, tie-break rounds, random fallback, and win-condition ordering match the PRD; and all frontend/backend checks and CI pass.
