package domain

func (t Ticket) Editable() bool {
	return t.Status == Queued || t.Status == InProgress || t.Status == Returned
}

func (t *Ticket) Edit(data TicketData) error {
	if !t.Editable() {
		return State()
	}

	if err := data.Validate(); err != nil {
		return err
	}

	if t.Cycle.FirstSubmittedAt != nil && !sameTime(t.Cycle.Deadline, data.Deadline) {
		return Invalid("deadline", "Срок фиксируется первой передачей текущего цикла")
	}

	t.Data = data
	t.Cycle.Deadline = data.Deadline
	t.Cycle.PlanningReason = data.PlanningReason

	return nil
}
