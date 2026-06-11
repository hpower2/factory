# factory — Roadmap

> **North Star:** become the test-data platform for Go — everything you need to feed tests, seed demos, and populate staging with realistic, safe data. Start as type-safe factories; end as the standard toolkit spanning factories, associations, synthetic generation, and production-data anonymization, the way `factory_bot` anchors Ruby's whole testing culture.

Go testing is mature on assertions and mocks but threadbare on *data*. There's no canonical `factory_bot`, no `Faker` consensus, no good story for seeding realistic graphs or safely cloning prod into staging. That whole lifecycle — build → associate → persist → generate → anonymize → snapshot — is unowned.

---

## The arc

### Phase 1 — The factory primitive (now → 3 months)
- **v0.1 (shipped):** generic `Build`/`BuildList`, named traits, concurrency-safe sequences.
- **v0.2 — associations:** sub-factory composition, has-one/has-many, lazy per-instance attributes.
- **v0.3 — persistence:** pluggable `Persister` (`Build` vs `Create`), tx-scoped factories, automatic cleanup for test isolation.
- **v0.4 — ergonomics:** `AfterBuild`/`AfterCreate` callbacks, `TryUse` (error not panic).

### Phase 2 — Realistic data (3 → 9 months)
Valid isn't enough; data should look real.

- **First-class `faker`:** locale-aware names, addresses, emails, companies — behind a build tag so the core stays dependency-free. Indonesian/SEA locales included (dogfooding KelasJenius).
- **Property-based generators:** integrate with Go fuzzing / `rapid` so a factory can emit randomized-but-valid instances for property tests.
- **Constraints & uniqueness:** declarative unique fields, value pools, referential integrity across associations.

### Phase 3 — Seeding & environments (9 → 18 months)
From one object to a whole database.

- **Seeder/CLI (`factoryctl`):** define datasets in Go (or YAML) and populate dev/staging/demo DBs reproducibly with a seed for determinism.
- **Fixtures:** load/dump factories to JSON/CSV golden datasets; snapshot & restore a test DB between runs for fast isolation.
- **Adapters:** `database/sql`, `pgx`, `gorm`, `ent`, `sqlc`, `bun`.

### Phase 4 — Production-data safety (18 → 30 months)
The high-value, high-trust frontier.

- **Anonymizer:** clone production into staging with PII masked/synthesized while preserving shape, distributions, and referential integrity — a genuinely hard, valuable, and largely unserved problem.
- **Subsetting:** pull a referentially-consistent slice of a huge prod DB for local dev.
- Deterministic, auditable transforms with a policy file.

### Phase 5 — Platform & sustainability (30 months+)
- Schema-driven codegen: emit factories from `sqlc`/`ent`/proto so new tables get factories for free.
- Optional hosted anonymization/subsetting pipeline as the sustainability model; core stays Apache-2.0.
- Cross-language story (the anonymizer/seeder isn't Go-specific).

---

## Sister projects this spawns
- **`faker-go`** — locale-aware fake data (SEA locales first-class).
- **`factoryctl`** — seeding/subsetting/anonymization CLI.
- **`anonymize`** — PII-safe prod→staging cloning.

## Moonshots
- "Clone prod to staging, safely, in one command" — the feature platform teams beg for.
- Schema-to-factories codegen so test data is never hand-written again.

## Near-term good first issues
- has-one sub-factory support + example.
- `AfterBuild` callback hook.
- `database/sql` persister + `Create`.
- `TryUse` (error instead of panic).
- Example suite for a `User`/`Post`/`Comment` graph.

## Non-goals
- The core stays reflection-free and dependency-free; faker/anonymizer live in sub-modules.
- Not a migration tool — it fills tables, it doesn't manage schema.
