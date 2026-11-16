package domain

import (
	"strings"
	"unicode/utf8"
)

func Text(value, field string, max int, required bool) (string, error) {
	v := strings.TrimSpace(value)
	if !utf8.ValidString(v) || (required && v == "") || utf8.RuneCountInString(v) > max {
		return "", Invalid(field, "Недопустимая длина текста")
	}
	return v, nil
}
