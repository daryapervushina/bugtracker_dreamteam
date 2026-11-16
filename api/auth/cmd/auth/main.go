package main

import (
	"bugtracker/auth/internal/bootstrap"
	"bugtracker/auth/internal/infrastructure/server"
)

func main() { server.Main("auth", bootstrap.Build) }
