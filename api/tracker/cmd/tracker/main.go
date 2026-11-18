package main

import (
	"bugtracker/tracker/internal/bootstrap"
	"bugtracker/tracker/internal/infrastructure/server"
)

func main() { server.Main("tracker", bootstrap.Build) }
