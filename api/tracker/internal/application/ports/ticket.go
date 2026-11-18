package ports

import (
	"context"

	"bugtracker/tracker/internal/application/dto"
	"bugtracker/tracker/internal/domain"
)

type CycleRecord struct {
	Cycle   domain.Cycle
	Current bool
	Release *domain.Release
}

type TicketRepository interface {
	Ticket(context.Context, string, string, bool) (domain.Ticket, error)
	InsertTicket(context.Context, domain.Ticket) error
	SaveTicket(context.Context, domain.Ticket, int64) error
	InsertAttempt(context.Context, string, domain.Attempt) error
	InsertReview(context.Context, string, domain.Review) error
	InsertRelease(context.Context, string, domain.Release) error
	Attempts(context.Context, string, string, int, int) ([]domain.Attempt, error)
	Cycles(context.Context, string, string, int, int) ([]CycleRecord, error)
	FindTickets(context.Context, dto.TicketFilter) ([]dto.TicketSummary, error)
}
