package usecases

import (
	"bugtracker/auth/internal/application"
	"bugtracker/auth/internal/application/identity"
	"bugtracker/auth/internal/application/ports"
)

type Set struct {
	Lookup         identity.Lookup
	Register       identity.Register
	Login          identity.Login
	Authenticate   identity.Authenticate
	Refresh        identity.Refresh
	Logout         identity.Logout
	ChangePassword identity.ChangePassword
}

func New(runtime *application.Runtime, security ports.Security) *Set {
	issuer := &identity.SessionIssuer{Runtime: runtime, Security: security}
	return &Set{
		Lookup:         identity.Lookup{Runtime: runtime},
		Register:       identity.Register{SessionIssuer: issuer},
		Login:          identity.Login{SessionIssuer: issuer},
		Authenticate:   identity.Authenticate{SessionIssuer: issuer},
		Refresh:        identity.Refresh{SessionIssuer: issuer},
		Logout:         identity.Logout{SessionIssuer: issuer},
		ChangePassword: identity.ChangePassword{SessionIssuer: issuer},
	}
}
