package domain

import "time"

type Team struct {
	ID, Name, TimeZone string
	Archived           bool
	Revision           int64
	CreatedAt          time.Time
}

type Membership struct {
	TeamID, UserID                   string
	Tester, Developer, Owner, Active bool
}

func (m Membership) CanTest() bool {
	return m.Active && m.Tester
}

func (m Membership) CanDevelop() bool {
	return m.Active && m.Developer
}

func (m Membership) CanManage() bool {
	return m.Active && m.Owner
}

func (m Membership) Validate() error {
	if !m.Tester && !m.Developer {
		return Invalid("roles", "Нужна хотя бы одна роль")
	}

	return nil
}

func (t Team) Writable() error {
	if t.Archived {
		return Fail("team_archived", "Команда находится в архиве")
	}

	return nil
}
