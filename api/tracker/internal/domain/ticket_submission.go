package domain

func (t *Ticket) Submit(a Attempt) error {
	if t.Status != InProgress {
		return State()
	}

	if t.AssigneeID == nil || *t.AssigneeID != a.AuthorID {
		return Forbidden()
	}

	if len(a.Links) == 0 {
		return Invalid("links", "Нужна хотя бы одна ссылка на исправление")
	}

	for i, l := range a.Links {
		field := FieldName("links", i) + ".url"

		if err := l.Validate(field); err != nil {
			return err
		}
	}

	var err error
	a.Build, err = Text(a.Build, "build", 200, false)
	if err != nil {
		return err
	}

	a.Tag, err = Text(a.Tag, "tag", 200, false)
	if err != nil {
		return err
	}

	a.Comment, err = Text(a.Comment, "comment", 5000, false)
	if err != nil {
		return err
	}

	a.TicketID = t.ID
	a.CycleID = t.Cycle.ID
	a.Number = t.AttemptCount + 1
	a.Timing = "NOT_APPLICABLE"

	if t.Cycle.FirstSubmittedAt == nil {
		at := a.SubmittedAt
		t.Cycle.FirstSubmittedAt = &at
		a.DeadlineSnapshot = t.Cycle.Deadline
		a.Timing = "FIRST_WITHOUT_DEADLINE"

		if t.Cycle.Deadline != nil {
			a.Timing = "FIRST_ON_TIME"
			if a.SubmittedAt.After(*t.Cycle.Deadline) {
				a.Timing = "FIRST_LATE"
			}
		}
	}

	t.LatestAttempt = &a
	t.AttemptCount = a.Number
	t.Status = InReview

	return nil
}
