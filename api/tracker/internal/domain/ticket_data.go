package domain

import "time"

type TicketData struct {
	Title, Description, ExpectedResult, ActualResult, Priority, PlanningReason string
	Steps                                                                      []string
	Deadline                                                                   *time.Time
	AttachmentIDs                                                              []string
}

func (d *TicketData) Validate() error {
	var err error
	for _, f := range []struct {
		p        *string
		name     string
		max      int
		required bool
	}{
		{&d.Title, "title", 200, true},
		{&d.Description, "description", 5000, true},
		{&d.ExpectedResult, "expected_result", 5000, true},
		{&d.ActualResult, "actual_result", 5000, true},
		{&d.PlanningReason, "planning_reason", 5000, false},
	} {
		*f.p, err = Text(*f.p, f.name, f.max, f.required)
		if err != nil {
			return err
		}
	}

	if d.Priority != "CRITICAL" && d.Priority != "HIGH" && d.Priority != "MEDIUM" && d.Priority != "LOW" {
		return Invalid("priority", "Неизвестный приоритет")
	}

	if len(d.Steps) < 1 || len(d.Steps) > 50 {
		return Invalid("steps", "Нужно от 1 до 50 шагов")
	}

	for i := range d.Steps {
		d.Steps[i], err = Text(d.Steps[i], FieldName("steps", i), 1000, true)
		if err != nil {
			return err
		}
	}

	if len(d.AttachmentIDs) > 10 {
		return Invalid("attachment_ids", "Допускается не более 10 файлов")
	}

	seen := map[string]bool{}
	for _, id := range d.AttachmentIDs {
		if seen[id] {
			return Invalid("attachment_ids", "Файлы не должны повторяться")
		}

		seen[id] = true
	}

	if d.Deadline != nil {
		if d.Deadline.Year() < 1 || d.Deadline.Year() > 9999 {
			return Invalid("deadline", "Недопустимая дата")
		}

		v := d.Deadline.UTC()
		d.Deadline = &v
	}

	return nil
}

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return a.Equal(*b)
}
