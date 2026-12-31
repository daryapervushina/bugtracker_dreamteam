package domain

import (
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

func Text(value, field string, max int, required bool) (string, error) {
	v := strings.TrimSpace(value)
	if !utf8.ValidString(v) || (required && v == "") || utf8.RuneCountInString(v) > max {
		return "", Invalid(field, "Недопустимая длина текста")
	}

	return v, nil
}

func HTTPS(value, field string) error {
	u, err := url.Parse(value)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(value) > 4096 {
		return Invalid(field, "Нужен абсолютный HTTPS URL без учётных данных")
	}

	return nil
}

var (
	commitPath = regexp.MustCompile(`/(?:commit|commits)/[^/]+/?$`)
	reviewPath = regexp.MustCompile(`/(?:merge_requests|pull|pull-requests)/[0-9]+/?$`)
)

type ChangeLink struct {
	Kind, URL string
}

func (l ChangeLink) Validate(field string) error {
	if err := HTTPS(l.URL, field); err != nil {
		return err
	}

	u, _ := url.Parse(l.URL)
	if (l.Kind == "COMMIT" && commitPath.MatchString(u.Path)) || (l.Kind == "MR_PR" && reviewPath.MatchString(u.Path)) {
		return nil
	}

	return Invalid(field, "Нужна ссылка на конкретный commit, MR или PR с соответствующим типом")
}

type (
	RepositoryLink struct {
		Name, URL string
	}
	Project struct {
		ID, TeamID, Name, Description, AuthorID string
		Repositories                            []RepositoryLink
		Revision                                int64
		CreatedAt                               time.Time
	}
)
