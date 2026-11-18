package domain

import "time"

type Ticket struct {
	ID, TeamID, ProjectID, AuthorID, ReviewerID string
	AssigneeID                                  *string
	Number                                      int
	Data                                        TicketData
	Status                                      Status
	Cycle                                       Cycle
	LatestAttempt                               *Attempt
	Release                                     *Release
	AttemptCount                                int
	Revision                                    int64
	CreatedAt, UpdatedAt                        time.Time
}
