# 001 Project scaffold
Tasks: Set up the Next.js/TypeScript frontend and a Go backend in `backend/`. Use Go `net/http`, `pgx` for PostgreSQL access, and `goose` for database migrations. Keep frontend and backend checks independently runnable.
Scripts: Frontend `lint`, `typecheck`, `test`, `build`; backend `gofmt`, `go vet ./...`, and `go test ./...`.
CI: `.github/workflows/ci.yml` runs the frontend and backend checks.
Done when: All configured checks and CI pass. Do not build the game UI or connect to a real AI provider (see task 008).
