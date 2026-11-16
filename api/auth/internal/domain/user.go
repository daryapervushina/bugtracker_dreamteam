package domain

import "time"

type User struct {
	ID, Name, Email, PasswordHash string
	CreatedAt                     time.Time
}
