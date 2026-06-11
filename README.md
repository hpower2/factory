# factory

Type-safe test data factories for Go — the `factory_bot`/`factory_boy` pattern, done with generics.

Tests need valid objects, but they only care about a field or two each. Hand-building full structs everywhere is noisy and breaks every time you add a field. A factory defines the blueprint once; each test overrides just what it cares about and gets a valid instance.

```go
type User struct {
    ID     int64
    Name   string
    Email  string
    Active bool
    Role   string
}

func Users() *factory.Factory[User] {
    f := factory.New(func() User {
        return User{Name: "Test User", Email: "user@example.com", Active: true, Role: "member"}
    })
    f.Define("admin", func(u *User) { u.Role = "admin" })
    f.Define("inactive", func(u *User) { u.Active = false })
    return f
}
```

```go
u  := Users().Build()                                   // all defaults
ada := Users().Build(func(u *User) { u.Name = "Ada" })  // override one field
adm := Users().Build(Users().Use("admin"))              // apply a named trait
both := Users().Build(Users().Use("admin", "inactive")) // stack traits
```

## Lists and unique values

`BuildList` makes N independent instances. Pull unique values from a `Sequence`:

```go
var emailSeq factory.Sequence
batch := Users().BuildList(100, func(u *User) {
    n := emailSeq.Next() // 1, 2, 3, ... concurrency-safe
    u.ID = n
    u.Email = fmt.Sprintf("user%d@example.com", n)
})
```

## Rules

- Builders apply **in order, later wins** — pass traits first, ad-hoc overrides last.
- `Use` panics on an unknown trait name, so typos fail loudly in tests.
- Everything is generic and allocation-light; no reflection, no struct tags, no codegen.

## Associations (has-one / sub-factory)

An attribute can be produced by another factory. `Assoc` builds a child and
wires it onto the parent — type-safe, no reflection:

```go
accounts.Build(
    factory.Assoc(users, func(a *Account, u User) { a.Owner = u },
        users.Use("admin")), // builders customize the child
)
```

## AfterBuild callbacks

Run hooks after all builders, in order, on every built instance:

```go
users.AfterBuild(func(u *User) { u.Email = u.Name + "@example.com" })
```

## TryUse

`Use` panics on an unknown trait; `TryUse` returns an error instead:

```go
b, err := users.TryUse("admin")
if errors.Is(err, factory.ErrUnknownTrait) { /* handle */ }
```

## Persistence: Build vs Create

The core defines a dependency-free `Persister[T]` interface and a `Create` path
(build then persist). A concrete `database/sql` persister ships in the
[`factory/sqlpersist`](sqlpersist) sub-module (its own `go.mod`):

```go
p := sqlpersist.New(db, func(u *User) (string, []any) {
    return "INSERT INTO users(name, email) VALUES(?, ?)", []any{u.Name, u.Email}
}).WithLastInsertID(func(u *User, id int64) { u.ID = id })

saved, err := users.Create(ctx, p, factory.Set(func(u *User) { u.Name = "Ada" }))
// saved.ID is the DB-assigned primary key
```

## API

- `New[T](base func() T) *Factory[T]`
- `(*Factory[T]).Define(name string, b Builder[T])` — register a trait
- `(*Factory[T]).Build(builders ...Builder[T]) T`
- `(*Factory[T]).BuildList(n int, builders ...Builder[T]) []T`
- `(*Factory[T]).Use(names ...string) Builder[T]` — apply traits by name (panics)
- `(*Factory[T]).TryUse(names ...string) (Builder[T], error)` — error variant
- `(*Factory[T]).AfterBuild(cb func(*T)) *Factory[T]` — post-build hook
- `(*Factory[T]).Create(ctx, p Persister[T], builders ...) (T, error)` — build + persist
- `(*Factory[T]).CreateList(ctx, p, n, builders ...) ([]T, error)`
- `Assoc[Parent, Child](child *Factory[Child], set func(*Parent, Child), ...) Builder[Parent]`
- `Persister[T]` / `PersisterFunc[T]` — persistence contract
- `Sequence` with `Next()` / `Reset()`

## Install

```sh
go get github.com/hpower2/factory
```

## License

MIT
