package application

import (
	"time"

	"bugtracker/tracker/internal/application/ports"
)

type Runtime struct {
	Store ports.UnitOfWork
}

func (s *Runtime) Now() time.Time {
	return time.Now().UTC()
}
