package sqlpersist_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/hpower2/factory"
	"github.com/hpower2/factory/sqlpersist"

	_ "modernc.org/sqlite" // pure-Go driver, registered as "sqlite"
)

type User struct {
	ID    int64
	Name  string
	Email string
	Role  string
}

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	_, err = db.ExecContext(context.Background(), `
		CREATE TABLE users (
			id    INTEGER PRIMARY KEY AUTOINCREMENT,
			name  TEXT NOT NULL,
			email TEXT NOT NULL,
			role  TEXT NOT NULL
		)`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}
	return db
}

func userFactory() *factory.Factory[User] {
	f := factory.New(func() User {
		return User{Name: "Test User", Email: "user@example.com", Role: "member"}
	})
	f.Define("admin", func(u *User) { u.Role = "admin" })
	return f
}

func TestCreateInsertsRowAndReturnsAssignedID(t *testing.T) {
	db := openDB(t)
	users := userFactory()

	p := sqlpersist.New(db, func(u *User) (string, []any) {
		return "INSERT INTO users(name, email, role) VALUES(?, ?, ?)",
			[]any{u.Name, u.Email, u.Role}
	}).WithLastInsertID(func(u *User, id int64) { u.ID = id })

	got, err := users.Create(context.Background(), p,
		users.Use("admin"),
		factory.Set(func(u *User) { u.Name = "Ada" }),
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.ID == 0 {
		t.Fatalf("expected DB-assigned ID, got 0: %+v", got)
	}
	if got.Name != "Ada" || got.Role != "admin" {
		t.Fatalf("built fields wrong: %+v", got)
	}

	// Verify the row really landed in the table with the returned ID.
	var name, role string
	err = db.QueryRowContext(context.Background(),
		"SELECT name, role FROM users WHERE id = ?", got.ID).Scan(&name, &role)
	if err != nil {
		t.Fatalf("readback: %v", err)
	}
	if name != "Ada" || role != "admin" {
		t.Fatalf("row mismatch: name=%q role=%q", name, role)
	}
}

func TestCreateListInsertsManyWithUniqueIDs(t *testing.T) {
	db := openDB(t)
	users := userFactory()
	var seq factory.Sequence

	p := sqlpersist.New(db, func(u *User) (string, []any) {
		return "INSERT INTO users(name, email, role) VALUES(?, ?, ?)",
			[]any{u.Name, u.Email, u.Role}
	}).WithLastInsertID(func(u *User, id int64) { u.ID = id })

	got, err := users.CreateList(context.Background(), p, 3,
		func(u *User) { u.Email = uniqueEmail(&seq) },
	)
	if err != nil {
		t.Fatalf("CreateList: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("want 3, got %d", len(got))
	}
	ids := map[int64]bool{}
	for _, u := range got {
		if u.ID == 0 || ids[u.ID] {
			t.Fatalf("bad/duplicate id: %+v", got)
		}
		ids[u.ID] = true
	}

	var count int
	if err := db.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 3 {
		t.Fatalf("want 3 rows, got %d", count)
	}
}

func TestCreateScopedToTransaction(t *testing.T) {
	db := openDB(t)
	users := userFactory()

	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	// Persister bound to the tx (Execer) — rollback discards everything.
	p := sqlpersist.New[User](tx, func(u *User) (string, []any) {
		return "INSERT INTO users(name, email, role) VALUES(?, ?, ?)",
			[]any{u.Name, u.Email, u.Role}
	}).WithLastInsertID(func(u *User, id int64) { u.ID = id })

	if _, err := users.Create(context.Background(), p); err != nil {
		t.Fatalf("Create in tx: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback: %v", err)
	}

	var count int
	if err := db.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Fatalf("rollback should leave 0 rows, got %d", count)
	}
}

func TestPersistInsertError(t *testing.T) {
	db := openDB(t)
	users := userFactory()
	// Bad SQL (missing column) -> Persist returns an error.
	p := sqlpersist.New(db, func(u *User) (string, []any) {
		return "INSERT INTO users(nope) VALUES(?)", []any{u.Name}
	})
	if _, err := users.Create(context.Background(), p); err == nil {
		t.Fatal("expected insert error")
	}
}

func uniqueEmail(seq *factory.Sequence) string {
	n := seq.Next()
	return "user" + itoa(n) + "@example.com"
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
