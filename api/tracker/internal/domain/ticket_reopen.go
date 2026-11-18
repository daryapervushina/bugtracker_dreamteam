package domain

func (t *Ticket) Reopen(c Cycle, actor string) error {
	if t.Status != Closed {
		return State()
	}

	var err error
	c.Reason, err = Text(c.Reason, "reason", 5000, true)
	if err != nil {
		return err
	}

	if c.Deadline != nil {
		if c.Deadline.Year() < 1 || c.Deadline.Year() > 9999 {
			return Invalid("deadline", "Недопустимая дата")
		}

		at := c.Deadline.UTC()
		c.Deadline = &at
	}

	c.PlanningReason, err = Text(c.PlanningReason, "planning_reason", 5000, false)
	if err != nil {
		return err
	}

	c.Number = t.Cycle.Number + 1
	c.OpenedBy = actor
	t.Cycle = c
	t.Status = Queued
	t.AssigneeID = nil
	t.ReviewerID = actor
	t.LatestAttempt = nil
	t.Release = nil
	t.Data.Deadline = c.Deadline
	t.Data.PlanningReason = c.PlanningReason

	return nil
}
