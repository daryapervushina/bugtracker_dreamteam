package dto

import "encoding/json"

type MutationResult struct {
	Data     json.RawMessage
	Replayed bool
}
