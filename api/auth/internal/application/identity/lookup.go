package identity

import (
	"context"

	"bugtracker/auth/internal/application"
	"bugtracker/auth/internal/application/dto"
	"bugtracker/auth/internal/domain"

	"github.com/google/uuid"
)

type Lookup struct{ *application.Runtime }

func (s Lookup) Execute(ctx context.Context, email string, ids []string) ([]dto.UserView, error) {
	if (email == "") == (len(ids) == 0) || len(ids) > 100 {
		return nil, domain.Invalid("users", "Укажите email или до 100 идентификаторов")
	}
	repo := s.Store.Read().Users
	if email != "" {
		normalized, err := application.NormalizeEmail(email)
		if err != nil {
			return nil, err
		}
		user, err := repo.UserByEmail(ctx, normalized, false)
		if err != nil {
			return nil, err
		}
		return []dto.UserView{{ID: user.ID, Name: user.Name, Email: user.Email}}, nil
	}
	for _, id := range ids {
		if _, err := uuid.Parse(id); err != nil {
			return nil, domain.Invalid("ids", "Некорректный идентификатор")
		}
	}
	users, err := repo.UsersByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := map[string]domain.User{}
	for _, user := range users {
		byID[user.ID] = user
	}
	result := make([]dto.UserView, 0, len(ids))
	for _, id := range ids {
		user, ok := byID[id]
		if !ok {
			return nil, domain.NotFound()
		}
		result = append(result, dto.UserView{ID: user.ID, Name: user.Name, Email: user.Email})
	}
	return result, nil
}
