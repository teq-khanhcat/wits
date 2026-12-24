# 010 Integration tests and CI

Tasks: Add Go integration tests for game startup, private views, descriptions, voting, results, and AI errors using the fake. Verify that CI runs the frontend `lint`, `typecheck`, `test`, and `build` checks plus backend `gofmt`, `go vet ./...`, and `go test ./...` specified in task 001.

Depends on: 003, 004, 005, 006, 007, 008, 009.

Done when: Tests prove that the client does not receive bot secrets and each bot receives only its own secret and public information; invalid actions do not change state; and all frontend/backend checks and CI pass.
