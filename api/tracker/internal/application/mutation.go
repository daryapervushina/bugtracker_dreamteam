package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/domain"
)

type mutation func(ports.Repositories, *domain.Team, domain.Membership) (any, error)

func (s *Runtime) Mutate(ctx context.Context, p ports.Principal, teamID, key, kind string, input any, exclusive bool, fn mutation) (dto.MutationResult, error) {
	var out dto.MutationResult

	if len(key) < 1 || len(key) > 128 {
		return out, domain.Invalid("Idempotency-Key", "Нужен ключ длиной 1–128 символов")
	}

	data, err := json.Marshal(struct {
		Kind, TeamID string
		Input        any
	}{kind, teamID, input})
	if err != nil {
		return out, err
	}

	hash := sha256.Sum256(data)
	fingerprint := hex.EncodeToString(hash[:])
	err = s.Store.Do(ctx, func(r ports.Repositories) error {
		now := s.Now()
		if e := Authenticated(ctx, r, p, now); e != nil {
			return e
		}

		old, e := r.Commands.Claim(ctx, p.UserID, key, fingerprint, now)
		if e != nil {
			return e
		}

		var team domain.Team
		var m domain.Membership

		if teamID != "" {
			lock := "SHARE"

			if exclusive {
				lock = "UPDATE"
			}

			var e error
			team, m, e = Access(ctx, r, p, teamID, lock, now)
			if e != nil {
				return e
			}
		}

		if old.Fingerprint != fingerprint {
			return domain.Fail("idempotency_conflict", "Ключ уже использован для другого запроса")
		}

		if old.Result != nil {
			if old.TeamID != "" && old.TeamID != teamID {
				if _, _, e = Access(ctx, r, p, old.TeamID, "SHARE", now); e != nil {
					return e
				}
			}

			out = dto.MutationResult{Data: old.Result, Replayed: true}

			return nil
		}

		result, e := fn(r, &team, m)
		if e != nil {
			return e
		}

		raw, e := json.Marshal(result)
		if e != nil {
			return e
		}

		scope := teamID

		if v, ok := result.(dto.TeamView); ok {
			scope = v.ID
		}

		if e = r.Commands.Complete(ctx, p.UserID, key, scope, raw); e != nil {
			return e
		}

		out.Data = raw

		return nil
	})

	return out, err
}
