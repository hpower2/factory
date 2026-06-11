package factory_test

import (
	"fmt"

	"github.com/hpower2/factory"
)

// This example builds an associated object graph — a User who authors several
// Posts, each carrying several Comments — entirely in memory (no database),
// using sub-factory composition (factory.Assoc), AfterBuild for wiring derived
// fields, and Sequences for unique ids and values. It mirrors the classic
// factory_bot "User has_many Posts, Post has_many Comments" scenario.

type ExUser struct {
	ID    int64
	Name  string
	Email string
}

type ExComment struct {
	ID     int64
	PostID int64
	Author ExUser
	Body   string
}

type ExPost struct {
	ID       int64
	Author   ExUser
	Title    string
	Comments []ExComment
}

func Example_userPostCommentGraph() {
	// Shared sequences give every entity a unique, deterministic id.
	var userSeq, postSeq, commentSeq factory.Sequence

	users := factory.New(func() ExUser {
		return ExUser{Name: "Test User"}
	})
	// AfterBuild assigns an id and derives the email from it, so every user
	// built (standalone or as an association) is internally consistent.
	users.AfterBuild(func(u *ExUser) {
		u.ID = userSeq.Next()
		if u.Email == "" {
			u.Email = fmt.Sprintf("user%d@example.com", u.ID)
		}
	})

	comments := factory.New(func() ExComment {
		return ExComment{Body: "Nice post!"}
	})
	comments.AfterBuild(func(c *ExComment) { c.ID = commentSeq.Next() })

	posts := factory.New(func() ExPost {
		return ExPost{Title: "Untitled"}
	})
	posts.AfterBuild(func(p *ExPost) { p.ID = postSeq.Next() })

	// Build one author...
	author := users.Build(func(u *ExUser) { u.Name = "Ada Lovelace" })

	// ...then two posts by that author, each with two comments. Assoc wires a
	// freshly-built commenter onto each comment (has-one), and we attach the
	// shared author + comment slice via per-post overrides (has-many).
	authored := posts.BuildList(2,
		func(p *ExPost) { p.Author = author },
		func(p *ExPost) {
			p.Title = fmt.Sprintf("Post by %s", p.Author.Name)
		},
		func(p *ExPost) {
			p.Comments = comments.BuildList(2,
				factory.Assoc(users, func(c *ExComment, u ExUser) { c.Author = u }),
			)
		},
	)

	for _, p := range authored {
		// Backfill the parent id onto each child now that the post id exists.
		for i := range p.Comments {
			p.Comments[i].PostID = p.ID
		}
		fmt.Printf("post #%d %q by %s with %d comments\n",
			p.ID, p.Title, p.Author.Name, len(p.Comments))
		for _, c := range p.Comments {
			fmt.Printf("  comment #%d on post #%d by %s: %q\n",
				c.ID, c.PostID, c.Author.Email, c.Body)
		}
	}

	// Output:
	// post #1 "Post by Ada Lovelace" by Ada Lovelace with 2 comments
	//   comment #1 on post #1 by user2@example.com: "Nice post!"
	//   comment #2 on post #1 by user3@example.com: "Nice post!"
	// post #2 "Post by Ada Lovelace" by Ada Lovelace with 2 comments
	//   comment #3 on post #2 by user4@example.com: "Nice post!"
	//   comment #4 on post #2 by user5@example.com: "Nice post!"
}
