# 002 Finalize MVP decisions

Tasks: Resolve the open product questions in section 10 of `docs/PRD.md` that are needed to implement the MVP: turn order, voting rules, ties and end conditions, the source and selection of word pairs, when secrets are revealed, bot behavior, AI failures, session identity, and persistence/recovery. The technical stack is selected: Next.js/TypeScript frontend, Go `net/http` backend, PostgreSQL with `pgx` and `goose`. Record decisions in the PRD or decision documents; do not infer unapproved game or session behavior.

Depends on: 001.

Done when: The PRD clearly distinguishes finalized rules from items deferred beyond the MVP, records the selected stack and persistence choice, and subsequent tasks can be implemented without making unresolved product decisions.
