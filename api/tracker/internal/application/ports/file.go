package ports

import (
	"context"
	"io"
	"time"

	"bugtracker/tracker/internal/application/dto"
)

type FileRepository interface {
	InsertUpload(context.Context, Upload) error
	Upload(context.Context, string, string, bool) (Upload, error)
	SetUploadStatus(context.Context, string, string) error
	LinkedTicket(context.Context, string) (string, error)
	ReplaceAttachments(context.Context, string, string, []string) error
	Attachments(context.Context, string, string, bool) ([]dto.AttachmentView, error)
	ClaimExpired(context.Context, time.Time, int) ([]Upload, error)
}

type ObjectStorage interface {
	Put(context.Context, string, string, io.Reader, int64) error
	Get(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
	Ready(context.Context) error
}

type Upload struct {
	ID, TeamID, ProjectID, UploaderID, FileName, MediaType, StorageKey, Status string
	Size                                                                       int64
	CreatedAt, ExpiresAt                                                       time.Time
}
