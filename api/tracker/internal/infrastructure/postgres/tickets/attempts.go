package tickets

import (
	"context"

	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) InsertAttempt(ctx context.Context, team string, a domain.Attempt) error {
	if e := r.Exec(ctx, db.Builder.Insert("fix_attempts").Columns("id", "team_id", "ticket_id", "cycle_id", "number", "author_id", "submitted_at", "deadline_snapshot", "timing", "build", "tag", "comment").Values(a.ID, team, a.TicketID, a.CycleID, a.Number, a.AuthorID, a.SubmittedAt, a.DeadlineSnapshot, a.Timing, a.Build, a.Tag, a.Comment)); e != nil {
		return e
	}

	for i, l := range a.Links {
		if e := r.Exec(ctx, db.Builder.Insert("change_links").Columns("attempt_id", "position", "kind", "url").Values(a.ID, i, l.Kind, l.URL)); e != nil {
			return e
		}
	}

	return nil
}

var attemptColumns = []string{
	"id::text",
	"ticket_id::text",
	"cycle_id::text",
	"number",
	"author_id::text",
	"submitted_at",
	"deadline_snapshot",
	"timing",
	"build",
	"tag",
	"comment",
}

func (r *Repository) Attempts(ctx context.Context, team, ticket string, cursor, limit int) ([]domain.Attempt, error) {
	b := db.Builder.Select(attemptColumns...).From("fix_attempts").Where(sq.Eq{"team_id": team, "ticket_id": ticket}).OrderBy("number DESC").Limit(uint64(limit))

	if cursor > 0 {
		b = b.Where(sq.Lt{"number": cursor})
	}

	return r.attemptRows(ctx, b)
}

func (r *Repository) attemptRows(ctx context.Context, b sq.SelectBuilder) ([]domain.Attempt, error) {
	rows, e := r.Query(ctx, b)
	if e != nil {
		return nil, e
	}

	out := []domain.Attempt{}
	for rows.Next() {
		var a domain.Attempt
		if e = rows.Scan(&a.ID, &a.TicketID, &a.CycleID, &a.Number, &a.AuthorID, &a.SubmittedAt, &a.DeadlineSnapshot, &a.Timing, &a.Build, &a.Tag, &a.Comment); e != nil {
			rows.Close()
			return nil, e
		}

		out = append(out, a)
	}

	e = rows.Err()
	rows.Close()

	if e != nil {
		return nil, e
	}

	for i := range out {
		a := &out[i]
		a.Links = []domain.ChangeLink{}
		links, e := r.Query(ctx, db.Builder.Select("kind", "url").From("change_links").Where(sq.Eq{"attempt_id": a.ID}).OrderBy("position"))
		if e != nil {
			return nil, e
		}

		for links.Next() {
			var l domain.ChangeLink
			if e = links.Scan(&l.Kind, &l.URL); e != nil {
				links.Close()
				return nil, e
			}

			a.Links = append(a.Links, l)
		}

		e = links.Err()
		links.Close()

		if e != nil {
			return nil, e
		}

		var v domain.Review
		e = r.Row(ctx, db.Builder.Select("result", "reason", "author_id::text", "recorded_at").From("reviews").Where(sq.Eq{"attempt_id": a.ID})).Scan(&v.Result, &v.Reason, &v.AuthorID, &v.RecordedAt)
		if e != nil && !db.IsMissing(e) {
			return nil, db.Translate(e)
		}

		if e == nil {
			a.Review = &v
		}
	}

	return out, nil
}
