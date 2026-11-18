package tickets

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"bugtracker/tracker/internal/application/dto"
)

func filterHash(f dto.TicketFilter) string {
	b, _ := json.Marshal(struct {
		Team, Project, Text, Status, Priority, Assignee, User string
		Mine, Overdue                                         bool
		From, To                                              any
	}{
		f.TeamID,
		f.ProjectID,
		f.Text,
		f.Status,
		f.Priority,
		f.AssigneeID,
		f.UserID,
		f.Mine,
		f.Overdue,
		f.DeadlineFrom,
		f.DeadlineTo,
	})
	h := sha256.Sum256(b)

	return hex.EncodeToString(h[:])
}
