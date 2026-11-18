package domain

import "time"

type Review struct {
	Result, Reason, AuthorID string
	RecordedAt               time.Time
}

type Attempt struct {
	ID, TicketID, CycleID, AuthorID, Timing, Build, Tag, Comment string
	Number                                                       int
	SubmittedAt                                                  time.Time
	DeadlineSnapshot                                             *time.Time
	Links                                                        []ChangeLink
	Review                                                       *Review
}
