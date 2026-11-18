package ports

import "context"

type Repositories struct {
	Users    UserRepository
	Teams    TeamRepository
	Projects ProjectRepository
	Tickets  TicketRepository
	Events   EventRepository
	Commands CommandRepository
	Files    FileRepository
}

type UnitOfWork interface {
	Read() Repositories
	Do(context.Context, func(Repositories) error) error
}
