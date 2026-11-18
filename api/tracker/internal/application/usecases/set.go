package usecases

import (
	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/files"
	"bugtracker/tracker/internal/application/ports"
	"bugtracker/tracker/internal/application/projects"
	"bugtracker/tracker/internal/application/teams"
	"bugtracker/tracker/internal/application/tickets"
)

type Set struct {
	Authenticate   Authenticate
	Profile        Profile
	CreateTeam     teams.Create
	EditTeam       teams.Edit
	ArchiveTeam    teams.Archive
	RestoreTeam    teams.Restore
	LeaveTeam      teams.Leave
	AddMember      teams.AddMember
	UpdateMember   teams.UpdateMember
	RemoveMember   teams.RemoveMember
	GetTeam        teams.Get
	Members        teams.ListMembers
	CreateProject  projects.Create
	UpdateProject  projects.Update
	GetProject     projects.Get
	Projects       projects.List
	CreateTicket   tickets.Create
	EditTicket     tickets.Edit
	AssignTicket   tickets.Assign
	ChangeReviewer tickets.ChangeReviewer
	StartTicket    tickets.Start
	SubmitFix      tickets.Submit
	ReviewFix      tickets.Review
	ReopenTicket   tickets.Reopen
	RecordRelease  tickets.RecordRelease
	GetTicket      tickets.Get
	FindTickets    tickets.Find
	Attempts       tickets.ListAttempts
	Cycles         tickets.ListCycles
	History        tickets.History
	UploadFile     files.Upload
	Download       files.Download
	Attachments    files.List
	CleanupUploads files.Cleanup
}

func New(runtime *application.Runtime, identity ports.Identity, objects ports.ObjectStorage) *Set {
	return &Set{
		Authenticate:   Authenticate{Identity: identity},
		Profile:        Profile{Runtime: runtime},
		CreateTeam:     teams.Create{Runtime: runtime},
		EditTeam:       teams.Edit{Runtime: runtime},
		ArchiveTeam:    teams.Archive{Runtime: runtime},
		RestoreTeam:    teams.Restore{Runtime: runtime},
		LeaveTeam:      teams.Leave{Runtime: runtime},
		AddMember:      teams.AddMember{Runtime: runtime},
		UpdateMember:   teams.UpdateMember{Runtime: runtime},
		RemoveMember:   teams.RemoveMember{Runtime: runtime},
		GetTeam:        teams.Get{Runtime: runtime},
		Members:        teams.ListMembers{Runtime: runtime},
		CreateProject:  projects.Create{Runtime: runtime},
		UpdateProject:  projects.Update{Runtime: runtime},
		GetProject:     projects.Get{Runtime: runtime},
		Projects:       projects.List{Runtime: runtime},
		CreateTicket:   tickets.Create{Runtime: runtime},
		EditTicket:     tickets.Edit{Runtime: runtime},
		AssignTicket:   tickets.Assign{Runtime: runtime},
		ChangeReviewer: tickets.ChangeReviewer{Runtime: runtime},
		StartTicket:    tickets.Start{Runtime: runtime},
		SubmitFix:      tickets.Submit{Runtime: runtime},
		ReviewFix:      tickets.Review{Runtime: runtime},
		ReopenTicket:   tickets.Reopen{Runtime: runtime},
		RecordRelease:  tickets.RecordRelease{Runtime: runtime},
		GetTicket:      tickets.Get{Runtime: runtime},
		FindTickets:    tickets.Find{Runtime: runtime},
		Attempts:       tickets.ListAttempts{Runtime: runtime},
		Cycles:         tickets.ListCycles{Runtime: runtime},
		History:        tickets.History{Runtime: runtime},
		UploadFile:     files.Upload{Runtime: runtime, Objects: objects},
		Download:       files.Download{Runtime: runtime, Objects: objects},
		Attachments:    files.List{Runtime: runtime},
		CleanupUploads: files.Cleanup{Runtime: runtime, Objects: objects},
	}
}
