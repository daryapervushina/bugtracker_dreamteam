package domain

type Status string

const (
	Queued     Status = "QUEUED"
	InProgress Status = "IN_PROGRESS"
	InReview   Status = "IN_REVIEW"
	Returned   Status = "RETURNED"
	Closed     Status = "CLOSED"
)
