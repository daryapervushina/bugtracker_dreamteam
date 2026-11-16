package domain

import "fmt"

type Error struct {
	Code    string
	Message string
	Fields  map[string]string
	Cause   error
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Cause
}

func Fail(code, message string) error {
	return &Error{Code: code, Message: message}
}

func Invalid(field, message string) error {
	return &Error{
		Code:    "validation_failed",
		Message: "Проверьте поля запроса",
		Fields:  map[string]string{field: message},
	}
}

func NotFound() error {
	return Fail("not_found", "Объект недоступен")
}

func Forbidden() error {
	return Fail("forbidden", "Действие недоступно")
}

func Conflict() error {
	return Fail("revision_conflict", "Данные изменились. Обновите карточку")
}

func State() error {
	return Fail("invalid_state", "Действие недоступно в текущем состоянии")
}

func CheckRevision(actual, expected int64) error {
	if actual != expected {
		return Conflict()
	}

	return nil
}

func FieldName(name string, n int) string {
	return fmt.Sprintf("%s.%d", name, n)
}
