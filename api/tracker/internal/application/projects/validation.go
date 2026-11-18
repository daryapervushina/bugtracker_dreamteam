package projects

import (
	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/domain"
)

func projectData(in dto.ProjectInput) (domain.Project, error) {
	var p domain.Project
	var err error
	p.Name, err = domain.Text(in.Name, "name", 200, true)
	if err != nil {
		return p, err
	}

	p.Description, err = domain.Text(in.Description, "description", 5000, true)
	if err != nil {
		return p, err
	}

	for _, v := range in.Repositories {
		n, e := domain.Text(v.Name, "repositories.name", 200, true)
		if e != nil {
			return p, e
		}

		if e = domain.HTTPS(v.URL, "repositories.url"); e != nil {
			return p, e
		}

		p.Repositories = append(p.Repositories, domain.RepositoryLink{Name: n, URL: v.URL})
	}

	return p, nil
}
