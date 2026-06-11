package factory

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

type User struct {
	ID     int64
	Name   string
	Email  string
	Active bool
	Role   string
}

func newUsers() *Factory[User] {
	f := New(func() User {
		return User{Name: "Test User", Email: "user@example.com", Active: true, Role: "member"}
	})
	f.Define("admin", func(u *User) { u.Role = "admin" })
	f.Define("inactive", func(u *User) { u.Active = false })
	return f
}

func TestBuildDefaults(t *testing.T) {
	u := newUsers().Build()
	if u.Name != "Test User" || u.Role != "member" || !u.Active {
		t.Fatalf("unexpected defaults: %+v", u)
	}
}

func TestBuildOverrideWins(t *testing.T) {
	u := newUsers().Build(func(u *User) { u.Name = "Ada" })
	if u.Name != "Ada" {
		t.Fatalf("override not applied: %+v", u)
	}
}

func TestTraitThenOverrideOrder(t *testing.T) {
	f := newUsers()
	// trait sets admin, then a later override changes role again -> later wins
	u := f.Build(f.Use("admin"), func(u *User) { u.Role = "owner" })
	if u.Role != "owner" {
		t.Fatalf("later builder should win, got role=%q", u.Role)
	}
}

func TestMultipleTraits(t *testing.T) {
	f := newUsers()
	u := f.Build(f.Use("admin", "inactive"))
	if u.Role != "admin" || u.Active {
		t.Fatalf("traits not both applied: %+v", u)
	}
}

func TestUnknownTraitPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic on unknown trait")
		}
	}()
	f := newUsers()
	f.Build(f.Use("nope"))
}

func TestBuildListWithSequence(t *testing.T) {
	f := newUsers()
	var seq Sequence
	users := f.BuildList(3, func(u *User) {
		n := seq.Next()
		u.ID = n
		u.Email = fmt.Sprintf("user%d@example.com", n)
	})
	if len(users) != 3 {
		t.Fatalf("got %d users, want 3", len(users))
	}
	seen := map[string]bool{}
	for i, u := range users {
		if u.ID != int64(i+1) {
			t.Fatalf("user %d has ID %d, want %d", i, u.ID, i+1)
		}
		if seen[u.Email] {
			t.Fatalf("duplicate email %q", u.Email)
		}
		seen[u.Email] = true
	}
}

func TestSequenceReset(t *testing.T) {
	var s Sequence
	s.Next()
	s.Next()
	s.Reset()
	if got := s.Next(); got != 1 {
		t.Fatalf("after reset got %d, want 1", got)
	}
}

// --- Issue #4: TryUse ---

func TestTryUseKnownTraits(t *testing.T) {
	f := newUsers()
	b, err := f.TryUse("admin", "inactive")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	u := f.Build(b)
	if u.Role != "admin" || u.Active {
		t.Fatalf("traits not applied: %+v", u)
	}
}

func TestTryUseUnknownReturnsError(t *testing.T) {
	f := newUsers()
	b, err := f.TryUse("admin", "nope")
	if b != nil {
		t.Fatal("expected nil builder on error")
	}
	if !errors.Is(err, ErrUnknownTrait) {
		t.Fatalf("expected ErrUnknownTrait, got %v", err)
	}
}

func TestTryUseIsAllOrNothing(t *testing.T) {
	// If any trait is unknown, the returned builder is nil and no partial
	// trait application happens.
	f := newUsers()
	_, err := f.TryUse("admin", "missing")
	if err == nil {
		t.Fatal("expected error")
	}
	u := f.Build() // unaffected
	if u.Role != "member" {
		t.Fatalf("factory state mutated: %+v", u)
	}
}

func TestUseStillPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected Use to panic on unknown trait")
		}
	}()
	newUsers().Use("nope")
}

// --- Issue #2: AfterBuild ---

func TestAfterBuildRunsAfterBuilders(t *testing.T) {
	f := newUsers()
	// Callback derives Email from Name; it must see the post-override Name.
	f.AfterBuild(func(u *User) {
		u.Email = u.Name + "@derived.test"
	})
	u := f.Build(func(u *User) { u.Name = "Ada" })
	if u.Email != "Ada@derived.test" {
		t.Fatalf("AfterBuild did not run last: %+v", u)
	}
}

func TestAfterBuildOrderedAndMultiple(t *testing.T) {
	f := newUsers()
	var order []string
	f.AfterBuild(func(u *User) { order = append(order, "first") })
	f.AfterBuild(func(u *User) { order = append(order, "second") })
	f.Build()
	if len(order) != 2 || order[0] != "first" || order[1] != "second" {
		t.Fatalf("callbacks not run in registration order: %v", order)
	}
}

func TestAfterBuildRunsForEachListItem(t *testing.T) {
	f := newUsers()
	var seq Sequence
	f.AfterBuild(func(u *User) { u.ID = seq.Next() })
	users := f.BuildList(3)
	for i, u := range users {
		if u.ID != int64(i+1) {
			t.Fatalf("item %d got ID %d, want %d", i, u.ID, i+1)
		}
	}
}

// --- Issue #1: has-one sub-factory composition ---

type Account struct {
	ID    int64
	Owner User
}

func TestAssocHasOne(t *testing.T) {
	users := newUsers()
	accounts := New(func() Account { return Account{} })
	a := accounts.Build(
		Assoc(users, func(acc *Account, u User) { acc.Owner = u },
			users.Use("admin"),
			func(u *User) { u.Name = "Root" }),
	)
	if a.Owner.Name != "Root" || a.Owner.Role != "admin" {
		t.Fatalf("sub-factory not composed: %+v", a)
	}
}

// --- Issue #3: Persister + Create in core (fake persister, no DB) ---

func TestCreateWithFakePersister(t *testing.T) {
	users := newUsers()
	var seq Sequence
	p := PersisterFunc[User](func(ctx context.Context, u *User) (User, error) {
		u.ID = seq.Next() // simulate DB-assigned id
		return *u, nil
	})
	got, err := users.Create(context.Background(), p, func(u *User) { u.Name = "Ada" })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != 1 || got.Name != "Ada" {
		t.Fatalf("create did not persist/build correctly: %+v", got)
	}
}

func TestCreateRunsAfterBuild(t *testing.T) {
	users := newUsers()
	users.AfterBuild(func(u *User) { u.Role = "callback" })
	p := PersisterFunc[User](func(ctx context.Context, u *User) (User, error) { return *u, nil })
	got, _ := users.Create(context.Background(), p)
	if got.Role != "callback" {
		t.Fatalf("AfterBuild should run before persist: %+v", got)
	}
}

func TestCreateNilPersister(t *testing.T) {
	_, err := newUsers().Create(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error for nil persister")
	}
}

func TestCreateListWithFakePersister(t *testing.T) {
	users := newUsers()
	var seq Sequence
	p := PersisterFunc[User](func(ctx context.Context, u *User) (User, error) {
		u.ID = seq.Next()
		return *u, nil
	})
	got, err := users.CreateList(context.Background(), p, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 3 || got[0].ID != 1 || got[2].ID != 3 {
		t.Fatalf("createlist wrong: %+v", got)
	}
}

func TestCreateListPropagatesError(t *testing.T) {
	users := newUsers()
	sentinel := errors.New("boom")
	calls := 0
	p := PersisterFunc[User](func(ctx context.Context, u *User) (User, error) {
		calls++
		if calls == 2 {
			return User{}, sentinel
		}
		return *u, nil
	})
	got, err := users.CreateList(context.Background(), p, 5)
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected sentinel error, got %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 successful create before error, got %d", len(got))
	}
}
