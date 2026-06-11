// Package sqlpersist provides a database/sql-backed factory.Persister so that
// factory.Create can write rows to a real (or in-memory) SQL database. It lives
// in its own Go module so the factory core stays dependency-free: only code
// that actually persists to SQL pulls in a database/sql driver.
//
// A Persister is constructed from an Insert function that turns a built value
// of type T into an INSERT statement (query + args). After the row is inserted,
// an optional Scan function reads back database-assigned columns (such as an
// auto-increment primary key) onto the value before it is returned.
//
//	p := sqlpersist.New(db, func(u *User) (string, []any) {
//	    return "INSERT INTO users(name, email) VALUES(?, ?)", []any{u.Name, u.Email}
//	}).WithLastInsertID(func(u *User, id int64) { u.ID = id })
//
//	created, err := userFactory.Create(ctx, p, factory.Set(func(u *User){ u.Name = "Ada" }))
package sqlpersist

import (
	"context"
	"database/sql"
	"fmt"
)

// Execer is the subset of *sql.DB / *sql.Tx that Persister needs, so a factory
// can be scoped to a transaction for automatic cleanup.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// InsertFunc maps a built value to the INSERT statement that persists it.
type InsertFunc[T any] func(v *T) (query string, args []any)

// ScanFunc reads database-assigned fields back onto the value after insert,
// given the sql.Result of the INSERT (e.g. to apply LastInsertId).
type ScanFunc[T any] func(v *T, res sql.Result) error

// Persister is a database/sql-backed factory.Persister[T]. It satisfies the
// core factory.Persister interface (Persist(ctx, *T) (T, error)).
type Persister[T any] struct {
	db     Execer
	insert InsertFunc[T]
	scan   ScanFunc[T]
}

// New builds a Persister that inserts T via the given InsertFunc against db
// (a *sql.DB, *sql.Tx, or anything implementing Execer).
func New[T any](db Execer, insert InsertFunc[T]) *Persister[T] {
	return &Persister[T]{db: db, insert: insert}
}

// WithScan sets a callback to read database-assigned columns back onto the
// value from the INSERT result. Returns the Persister for chaining.
func (p *Persister[T]) WithScan(scan ScanFunc[T]) *Persister[T] {
	p.scan = scan
	return p
}

// WithLastInsertID is a convenience for the common case of writing the
// auto-increment primary key (from Result.LastInsertId) back onto the value.
func (p *Persister[T]) WithLastInsertID(set func(v *T, id int64)) *Persister[T] {
	return p.WithScan(func(v *T, res sql.Result) error {
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		set(v, id)
		return nil
	})
}

// Persist inserts v into the database and returns the persisted value, applying
// any Scan callback so database-assigned fields are present on the result. It
// implements factory.Persister[T].
func (p *Persister[T]) Persist(ctx context.Context, v *T) (T, error) {
	if p.db == nil {
		var zero T
		return zero, fmt.Errorf("sqlpersist: nil db")
	}
	if p.insert == nil {
		var zero T
		return zero, fmt.Errorf("sqlpersist: nil insert func")
	}
	query, args := p.insert(v)
	res, err := p.db.ExecContext(ctx, query, args...)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("sqlpersist: insert: %w", err)
	}
	if p.scan != nil {
		if err := p.scan(v, res); err != nil {
			var zero T
			return zero, fmt.Errorf("sqlpersist: scan: %w", err)
		}
	}
	return *v, nil
}
