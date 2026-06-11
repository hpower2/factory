# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **Associations (has-one / sub-factory composition):** `factory.Assoc` builds a
  child value from another `Factory` and wires it onto a parent attribute,
  fully type-safe and reflection-free.
- **`AfterBuild` callbacks:** register one or more `func(*T)` hooks that run
  after all builders, in registration order, on every `Build`/`BuildList` item
  (and before persist on `Create`).
- **Persistence (`Persister` + `Create`):** core defines a dependency-free
  `Persister[T]` interface plus `Create`/`CreateList` (build then persist). A
  concrete `database/sql` persister lives in the new `factory/sqlpersist`
  sub-module (own `go.mod`), tested against pure-Go `modernc.org/sqlite`:
  `Create` inserts a row and returns the object with DB-assigned fields.
- **`TryUse`:** error-returning counterpart to `Use` (wraps `ErrUnknownTrait`)
  for graceful handling of missing traits; `Use` still panics for back-compat.
- **Relational example:** `Example_userPostCommentGraph` builds an associated
  `User -> Posts -> Comments` graph using sub-factories and sequences (no DB).

- Initial v0.1 implementation: generics-based test data factories with generic
  `Build`/`BuildList`, named traits, and concurrency-safe sequences. See
  [ROADMAP.md](ROADMAP.md) for what comes next.
