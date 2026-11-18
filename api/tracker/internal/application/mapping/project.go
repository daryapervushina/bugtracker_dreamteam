package mapping

import (
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/domain"
)

func ToProjectView(p domain.Project) dto.ProjectView {
	v := dto.ProjectView{
		ID:           p.ID,
		TeamID:       p.TeamID,
		Name:         p.Name,
		Description:  p.Description,
		AuthorID:     p.AuthorID,
		Revision:     p.Revision,
		CreatedAt:    p.CreatedAt,
		Repositories: []dto.RepositoryView{},
	}
	for _, r := range p.Repositories {
		v.Repositories = append(v.Repositories, dto.RepositoryView{Name: r.Name, URL: r.URL})
	}

	return v
}
