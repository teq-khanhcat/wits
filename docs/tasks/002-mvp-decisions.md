# 002 Finalize MVP decisions

Tasks: Keep the finalized MVP rules and deferred scope recorded in `docs/PRD.md` and decision documents: turn order, voting/tie-break rules, end conditions, word-pair source, secret reveal, bot behavior, AI failures, anonymous session identity, and recovery scope. The technical stack is selected: Next.js/TypeScript frontend, Go `net/http` backend, PostgreSQL with `pgx` and `goose`. Do not infer additional product behavior from implementation choices.

Depends on: 001.

Done when: The PRD clearly distinguishes finalized rules from deferred scope, records the selected stack and PostgreSQL persistence/recovery scope, and subsequent tasks can be implemented without making unresolved product decisions.
