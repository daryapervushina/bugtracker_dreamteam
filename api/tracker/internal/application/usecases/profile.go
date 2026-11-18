package usecases

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/application/ports"
)

type Profile struct{ *application.Runtime }

func (s Profile) Execute(ctx context.Context, p ports.Principal) (dto.ProfileView, error) {
	r := s.Store.Read()
	u, err := r.Users.UserByID(ctx, p.UserID, false)
	if err != nil {
		return dto.ProfileView{}, err
	}
	teams, err := r.Teams.TeamsForUser(ctx, p.UserID)
	return dto.ProfileView{UserView: dto.UserView{ID: u.ID, Name: u.Name, Email: u.Email}, Teams: teams}, err
}
