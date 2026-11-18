package dto

import "time"

type RepositoryView struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type ProjectInput struct {
	Name         string           `json:"name"`
	Description  string           `json:"description"`
	Repositories []RepositoryView `json:"repositories"`
}

type ProjectView struct {
	ID           string           `json:"id"`
	TeamID       string           `json:"team_id"`
	Name         string           `json:"name"`
	Description  string           `json:"description"`
	AuthorID     string           `json:"author_id"`
	Revision     int64            `json:"revision"`
	CreatedAt    time.Time        `json:"created_at"`
	Repositories []RepositoryView `json:"repositories"`
}

type ProjectPage struct {
	Items      []ProjectView `json:"items"`
	NextCursor string        `json:"next_cursor,omitempty"`
}
