package domain

func (t *Ticket) RecordReview(attemptID string, r Review) error {
	if t.Status != InReview {
		return State()
	}

	if t.ReviewerID != r.AuthorID {
		return Forbidden()
	}

	if t.LatestAttempt == nil || t.LatestAttempt.ID != attemptID || t.LatestAttempt.CycleID != t.Cycle.ID {
		return Fail("attempt_mismatch", "Выбрана другая попытка")
	}

	if t.LatestAttempt.Review != nil {
		return Fail("already_reviewed", "Попытка уже проверена")
	}

	var err error
	r.Reason, err = Text(r.Reason, "reason", 5000, r.Result == "RETURNED")
	if err != nil {
		return err
	}

	switch r.Result {
	case "ACCEPTED":
		t.Status = Closed
		at := r.RecordedAt
		t.Cycle.ClosedAt = &at
	case "RETURNED":
		t.Status = Returned
	default:
		return Invalid("result", "Неизвестный результат проверки")
	}

	t.LatestAttempt.Review = &r

	return nil
}
