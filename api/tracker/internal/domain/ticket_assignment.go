package domain

func (t *Ticket) Assign(id *string) error {
	if !t.Editable() {
		return State()
	}

	if id == nil && t.Status != Queued {
		return Invalid("assignee_id", "В работе и на доработке нужен исполнитель")
	}

	t.AssigneeID = id

	return nil
}

func (t *Ticket) Start(actor string) error {
	if t.Status != Queued && t.Status != Returned {
		return State()
	}

	if t.AssigneeID != nil && *t.AssigneeID != actor {
		return Forbidden()
	}

	if t.Status == Returned && t.AssigneeID == nil {
		return State()
	}

	t.AssigneeID = &actor
	t.Status = InProgress

	return nil
}
