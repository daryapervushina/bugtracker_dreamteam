package domain

import "time"

type Cycle struct {
	ID, OpenedBy, Reason, PlanningReason string
	Number                               int
	OpenedAt                             time.Time
	ClosedAt, Deadline, FirstSubmittedAt *time.Time
}
