package ports

import (
	"context"
	"encoding/json"
	"time"
)

type CommandRepository interface {
	Claim(context.Context, string, string, string, time.Time) (CommandRecord, error)
	Complete(context.Context, string, string, string, json.RawMessage) error
}

type CommandRecord struct {
	Fingerprint, TeamID string
	Result              json.RawMessage
}
