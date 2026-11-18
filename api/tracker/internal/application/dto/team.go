package dto

import "time"

type TeamInput struct {
	Name     string `json:"name"`
	TimeZone string `json:"time_zone"`
}

type MemberInput struct {
	Email   string   `json:"email,omitempty"`
	Roles   []string `json:"roles"`
	IsOwner bool     `json:"is_owner"`
}

type TeamView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	TimeZone  string    `json:"time_zone"`
	Archived  bool      `json:"archived"`
	Revision  int64     `json:"revision"`
	CreatedAt time.Time `json:"created_at"`
	Roles     []string  `json:"roles"`
	IsOwner   bool      `json:"is_owner"`
}

type MemberView struct {
	UserID  string   `json:"user_id"`
	Name    string   `json:"name"`
	Email   string   `json:"email,omitempty"`
	Roles   []string `json:"roles"`
	IsOwner bool     `json:"is_owner"`
	Active  bool     `json:"active"`
}

type MembersView struct {
	Items    []MemberView `json:"items"`
	Revision int64        `json:"revision"`
}
