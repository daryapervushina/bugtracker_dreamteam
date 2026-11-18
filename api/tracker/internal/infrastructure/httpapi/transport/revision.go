package transport

type RevisionInput struct {
	ExpectedRevision *int64 `json:"expected_revision"`
}
