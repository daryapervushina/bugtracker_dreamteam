package identity

import (
	"unicode/utf8"

	"bugtracker/auth/internal/domain"
)

func validatePassword(v string) error {
	n := utf8.RuneCountInString(v)
	if !utf8.ValidString(v) || n < 12 || n > 128 {
		return domain.Invalid("password", "Пароль должен содержать от 12 до 128 символов")
	}

	return nil
}
