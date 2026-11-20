package main

import (
	"bugtracker/notifications/internal/bootstrap"
	"bugtracker/notifications/internal/infrastructure/server"
)

func main() { server.Main("notifications", bootstrap.Build) }
