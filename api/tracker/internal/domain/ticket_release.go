package domain

import "time"

func (t *Ticket) RecordRelease(cycleID string, r Release, today string) error {
	if t.Status != Closed || t.Cycle.ID != cycleID {
		return State()
	}

	if t.Release != nil {
		return Fail("release_exists", "Релиз уже записан")
	}

	var err error
	r.Version, err = Text(r.Version, "version", 200, true)
	if err != nil {
		return err
	}

	date, err := time.Parse(time.DateOnly, r.PublishedDate)
	if err != nil || date.Year() < 1 || date.Format(time.DateOnly) > today {
		return Invalid("published_date", "Нужна дата публикации не в будущем")
	}

	if r.URL != "" {
		if err := HTTPS(r.URL, "url"); err != nil {
			return err
		}
	}

	t.Release = &r

	return nil
}
