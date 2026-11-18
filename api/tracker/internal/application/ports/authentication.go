package ports

import "context"

type Identity interface {
	Authenticate(context.Context, string) (Principal, error)
}
