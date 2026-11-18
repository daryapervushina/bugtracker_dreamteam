package ports

import (
	"context"

	"bugtracker/tracker/internal/domain"
)

type ProjectRepository interface {
	InsertProject(context.Context, domain.Project) error
	Project(context.Context, string, string, bool) (domain.Project, error)
	SaveProject(context.Context, domain.Project, int64) error
	Projects(context.Context, string, int, string) ([]domain.Project, error)
	NextTicketNumber(context.Context, string, string) (int, error)
}
