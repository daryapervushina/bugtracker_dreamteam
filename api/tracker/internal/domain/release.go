package domain

import "time"

type Release struct {
	Version, PublishedDate, URL, RecordedBy string
	RecordedAt                              time.Time
}
