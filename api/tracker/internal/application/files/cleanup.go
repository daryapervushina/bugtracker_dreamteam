package files

import (
	"context"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/application/ports"
)

type Cleanup struct {
	*application.Runtime
	Objects ports.ObjectStorage
}

func (s Cleanup) Execute(ctx context.Context) error {
	var files []ports.Upload

	err := s.Store.Do(ctx, func(r ports.Repositories) error {
		var e error
		files, e = r.Files.ClaimExpired(ctx, s.Now(), 100)

		return e
	})
	if err != nil {
		return err
	}

	var first error
	for _, u := range files {
		if e := s.Objects.Delete(ctx, u.StorageKey); e != nil {
			if first == nil {
				first = e
			}

			continue
		}

		if e := s.Store.Read().Files.SetUploadStatus(ctx, u.ID, "DELETED"); e != nil && first == nil {
			first = e
		}
	}

	return first
}
