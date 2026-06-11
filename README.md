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

## API

- `New[T](base func() T) *Factory[T]`
- `(*Factory[T]).Define(name string, b Builder[T])` — register a trait
- `(*Factory[T]).Build(builders ...Builder[T]) T`
- `(*Factory[T]).BuildList(n int, builders ...Builder[T]) []T`
- `(*Factory[T]).Use(names ...string) Builder[T]` — apply traits by name
- `Sequence` with `Next()` / `Reset()`

## Install

```sh
go get github.com/hpower2/factory
```

## License

MIT
