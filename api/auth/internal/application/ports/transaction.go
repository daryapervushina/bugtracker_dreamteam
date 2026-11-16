package ports

import "context"

type Repositories struct {
	Users    UserRepository
	Sessions SessionRepository
}

type UnitOfWork interface {
	Read() Repositories
	Do(context.Context, func(Repositories) error) error
}
