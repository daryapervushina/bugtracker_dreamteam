package identity

import (
	"context"
	"time"

	"bugtracker/auth/internal/domain"
	"bugtracker/auth/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) InsertSession(ctx context.Context, s domain.Session) error {
	return r.Exec(ctx, db.Builder.Insert("sessions").Columns("id", "user_id", "expires_at").Values(s.ID, s.UserID, s.ExpiresAt))
}

func (r *Repository) Session(ctx context.Context, id string, lock bool) (domain.Session, error) {
	b := db.Builder.Select("id::text", "user_id::text", "expires_at", "revoked_at").From("sessions").Where(sq.Eq{"id": id})

	if lock {
		b = b.Suffix("FOR UPDATE")
	}

	var s domain.Session

	e := r.Row(ctx, b).Scan(&s.ID, &s.UserID, &s.ExpiresAt, &s.RevokedAt)

	return s, db.Translate(e)
}

func (r *Repository) InsertRefresh(ctx context.Context, t domain.RefreshToken) error {
	return r.Exec(ctx, db.Builder.Insert("refresh_tokens").Columns("hash", "session_id", "expires_at").Values(t.Hash, t.SessionID, t.ExpiresAt))
}

func (r *Repository) Refresh(ctx context.Context, hash string) (domain.RefreshToken, error) {
	var t domain.RefreshToken

	e := r.Row(ctx, db.Builder.Select("hash", "session_id::text", "expires_at", "used_at").From("refresh_tokens").Where(sq.Eq{"hash": hash})).Scan(&t.Hash, &t.SessionID, &t.ExpiresAt, &t.UsedAt)

	return t, db.Translate(e)
}

func (r *Repository) UseRefresh(ctx context.Context, hash string, now time.Time) error {
	return r.CAS(ctx, db.Builder.Update("refresh_tokens").Set("used_at", now).Where(sq.Eq{"hash": hash, "used_at": nil}))
}

func (r *Repository) RevokeSession(ctx context.Context, id string, now time.Time) error {
	return r.Exec(ctx, db.Builder.Update("sessions").Set("revoked_at", now).Where(sq.Eq{"id": id, "revoked_at": nil}))
}

func (r *Repository) RevokeUserSessions(ctx context.Context, user string, now time.Time) error {
	return r.Exec(ctx, db.Builder.Update("sessions").Set("revoked_at", now).Where(sq.Eq{"user_id": user, "revoked_at": nil}))
}
