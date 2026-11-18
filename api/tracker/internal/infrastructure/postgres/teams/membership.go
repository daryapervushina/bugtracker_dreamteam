package teams

import (
	"context"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/postgres/db"

	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) Membership(ctx context.Context, team, user string) (domain.Membership, error) {
	m := domain.Membership{TeamID: team, UserID: user}
	e := r.Row(ctx, db.Builder.Select("tester", "developer", "owner", "active").From("team_memberships").Where(sq.Eq{"team_id": team, "user_id": user})).Scan(&m.Tester, &m.Developer, &m.Owner, &m.Active)

	return m, db.Translate(e)
}

func (r *Repository) PutMembership(ctx context.Context, m domain.Membership) error {
	return r.Exec(ctx, db.Builder.Insert("team_memberships").Columns("team_id", "user_id", "tester", "developer", "owner", "active").Values(m.TeamID, m.UserID, m.Tester, m.Developer, m.Owner, m.Active).Suffix("ON CONFLICT (team_id,user_id) DO UPDATE SET tester=excluded.tester,developer=excluded.developer,owner=excluded.owner,active=excluded.active"))
}

func (r *Repository) Members(ctx context.Context, team string) ([]ports.MemberRecord, error) {
	rows, e := r.Query(ctx, db.Builder.Select("m.user_id::text", "m.tester", "m.developer", "m.owner", "m.active").From("team_memberships m").Where(sq.Eq{"m.team_id": team}).OrderBy("m.user_id"))
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []ports.MemberRecord{}
	for rows.Next() {
		v := ports.MemberRecord{Membership: domain.Membership{TeamID: team}}
		if e = rows.Scan(&v.Membership.UserID, &v.Membership.Tester, &v.Membership.Developer, &v.Membership.Owner, &v.Membership.Active); e != nil {
			return nil, e
		}

		out = append(out, v)
	}

	return out, rows.Err()
}

func (r *Repository) TeamsForUser(ctx context.Context, user string) ([]dto.TeamView, error) {
	rows, e := r.Query(ctx, db.Builder.Select("t.id::text", "t.name", "t.time_zone", "t.archived", "t.revision", "t.created_at", "m.tester", "m.developer", "m.owner").From("teams t").Join("team_memberships m ON m.team_id=t.id").Where(sq.Eq{"m.user_id": user, "m.active": true}).OrderBy("t.created_at", "t.id"))
	if e != nil {
		return nil, e
	}
	defer rows.Close()

	out := []dto.TeamView{}
	for rows.Next() {
		v := dto.TeamView{Roles: []string{}}
		var tester, developer bool
		if e = rows.Scan(&v.ID, &v.Name, &v.TimeZone, &v.Archived, &v.Revision, &v.CreatedAt, &tester, &developer, &v.IsOwner); e != nil {
			return nil, e
		}

		if tester {
			v.Roles = append(v.Roles, "TESTER")
		}

		if developer {
			v.Roles = append(v.Roles, "DEVELOPER")
		}

		out = append(out, v)
	}

	return out, rows.Err()
}

func (r *Repository) OwnerCount(ctx context.Context, team string) (int, error) {
	var n int

	e := r.Row(ctx, db.Builder.Select("count(*)").From("team_memberships").Where(sq.Eq{"team_id": team, "owner": true, "active": true})).Scan(&n)

	return n, e
}
