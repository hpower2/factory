// Package factory builds test data the way factory_bot (Ruby) and factory_boy
// (Python) do, but type-safe with Go generics. Define a blueprint once, then
// produce as many valid instances as a test needs — overriding only the fields
// that matter to the case at hand, and pulling unique values from sequences.
//
//	users := factory.New(func() User {
//	    return User{Name: "Test User", Email: "user@example.com", Active: true}
//	})
//	u := users.Build(func(u *User) { u.Name = "Ada" })
//	admins := users.BuildList(3, users.Use("admin"))
package factory

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
)

// Builder mutates a pointer to T in place. Overrides and traits are Builders.
type Builder[T any] func(*T)

// Factory produces values of type T from a base blueprint plus named traits.
type Factory[T any] struct {
	base   func() T
	traits map[string]Builder[T]
	after  []func(*T)
}

// New creates a Factory whose base blueprint returns a fully-valid T.
func New[T any](base func() T) *Factory[T] {
	return &Factory[T]{base: base, traits: map[string]Builder[T]{}}
}

// Define registers a named trait — a reusable bundle of overrides (e.g.
// "admin", "deleted") that can be applied by name. Returns the Factory for
// chaining.
func (f *Factory[T]) Define(name string, b Builder[T]) *Factory[T] {
	f.traits[name] = b
	return f
}

// Build produces one T: the base blueprint with the given builders applied in
// order. Later builders win, so pass traits first and ad-hoc overrides last.
// AfterBuild callbacks (registered via AfterBuild) run last, in registration
// order, after all builders have been applied.
func (f *Factory[T]) Build(builders ...Builder[T]) T {
	v := f.base()
	for _, b := range builders {
		if b != nil {
			b(&v)
		}
	}
	for _, cb := range f.after {
		if cb != nil {
			cb(&v)
		}
	}
	return v
}

// AfterBuild registers a callback that runs after every Build (and BuildList
// item), once all builders have been applied and just before the value is
// returned. Multiple callbacks run in registration order. Use it for derived
// fields, invariants, or wiring up associations. Returns the Factory for
// chaining.
func (f *Factory[T]) AfterBuild(cb func(*T)) *Factory[T] {
	f.after = append(f.after, cb)
	return f
}

// BuildList produces n independent T values, applying builders to each. A
// builder closing over a Sequence yields unique values per item.
func (f *Factory[T]) BuildList(n int, builders ...Builder[T]) []T {
	if n < 0 {
		n = 0
	}
	out := make([]T, n)
	for i := 0; i < n; i++ {
		out[i] = f.Build(builders...)
	}
	return out
}

// ErrUnknownTrait is returned by TryUse when a requested trait name was never
// registered via Define. Match it with errors.Is.
var ErrUnknownTrait = errors.New("factory: unknown trait")

// Use returns a Builder that applies the named traits (registered via Define),
// in order. It panics if a trait is unknown, surfacing typos at test time. For
// a non-panicking variant that reports missing traits as an error, see TryUse.
func (f *Factory[T]) Use(names ...string) Builder[T] {
	b, err := f.TryUse(names...)
	if err != nil {
		panic(err.Error())
	}
	return b
}

// TryUse is the error-returning counterpart to Use. It validates that every
// requested trait exists up front and returns a Builder applying them in order,
// or (nil, error) wrapping ErrUnknownTrait if any name is unknown. This lets
// callers handle missing traits gracefully instead of panicking.
func (f *Factory[T]) TryUse(names ...string) (Builder[T], error) {
	for _, n := range names {
		if _, ok := f.traits[n]; !ok {
			return nil, fmt.Errorf("%w: %q", ErrUnknownTrait, n)
		}
	}
	return func(v *T) {
		for _, n := range names {
			f.traits[n](v)
		}
	}, nil
}

// Set is a convenience for a one-field override builder.
//
//	users.Build(factory.Set(func(u *User) { u.Name = "Ada" }))
func Set[T any](fn func(*T)) Builder[T] { return fn }

// Assoc returns a Builder that builds a value from a sub-factory and assigns it
// onto the parent via set. This is the has-one / sub-factory composition
// primitive: a parent attribute is produced by another Factory. The optional
// builders are applied to the child build, so each association can be
// customized per parent.
//
//	postFactory.Build(
//	    factory.Assoc(userFactory, func(p *Post, u User) { p.Author = u }),
//	)
//
// Assoc is reflection-free and fully type-safe: Child and Parent are distinct
// type parameters, and set wires the built child into the parent however the
// caller's struct shape requires (by value, pointer, ID, appended slice, ...).
func Assoc[Parent any, Child any](child *Factory[Child], set func(*Parent, Child), builders ...Builder[Child]) Builder[Parent] {
	return func(p *Parent) {
		c := child.Build(builders...)
		set(p, c)
	}
}

// Persister persists a built value of type T, returning the (possibly mutated)
// persisted value — e.g. with a database-assigned primary key — and any error.
// It is a pure interface so the core stays dependency-free; concrete adapters
// (such as a database/sql persister) live in sub-modules and only need to
// satisfy this contract. The pointer is the just-built instance; an
// implementation may write back generated fields onto it before returning.
type Persister[T any] interface {
	Persist(ctx context.Context, v *T) (T, error)
}

// PersisterFunc adapts a plain function to the Persister interface.
type PersisterFunc[T any] func(ctx context.Context, v *T) (T, error)

// Persist calls the underlying function.
func (fn PersisterFunc[T]) Persist(ctx context.Context, v *T) (T, error) {
	return fn(ctx, v)
}

// Create builds a T (exactly as Build does, including AfterBuild callbacks) and
// then hands it to the given Persister, returning the persisted value. This is
// the persistence counterpart to Build: Build gives you an in-memory object,
// Create gives you a saved one. The core defines only the Persister contract;
// supply a concrete persister (see the sqlpersist sub-module for a database/sql
// implementation) to actually write rows.
func (f *Factory[T]) Create(ctx context.Context, p Persister[T], builders ...Builder[T]) (T, error) {
	if p == nil {
		var zero T
		return zero, errors.New("factory: Create called with nil Persister")
	}
	v := f.Build(builders...)
	return p.Persist(ctx, &v)
}

// CreateList builds and persists n independent T values, returning the
// persisted results. It stops and returns the first persistence error.
func (f *Factory[T]) CreateList(ctx context.Context, p Persister[T], n int, builders ...Builder[T]) ([]T, error) {
	if n < 0 {
		n = 0
	}
	out := make([]T, 0, n)
	for i := 0; i < n; i++ {
		v, err := f.Create(ctx, p, builders...)
		if err != nil {
			return out, err
		}
		out = append(out, v)
	}
	return out, nil
}

// Sequence yields a monotonically increasing counter, safe for concurrent use.
// Use it to give each built instance a unique value.
//
//	var emailSeq factory.Sequence
//	users.BuildList(3, func(u *User) {
//	    u.Email = fmt.Sprintf("user%d@example.com", emailSeq.Next())
//	})
type Sequence struct{ n int64 }

// Next returns the next value in the sequence, starting at 1.
func (s *Sequence) Next() int64 { return atomic.AddInt64(&s.n, 1) }

// Reset sets the sequence back to 0 (next Next() returns 1).
func (s *Sequence) Reset() { atomic.StoreInt64(&s.n, 0) }
