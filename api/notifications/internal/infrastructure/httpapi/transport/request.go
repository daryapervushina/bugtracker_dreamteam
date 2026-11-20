package transport

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"bugtracker/notifications/internal/domain"
)

func Decode(w http.ResponseWriter, r *http.Request, v any) error {
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		return domain.Fail("invalid_json", "Нужен Content-Type application/json")
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()

	if e := d.Decode(v); e != nil {
		return domain.Fail("invalid_json", "Некорректный JSON или неизвестное поле")
	}

	var extra any
	if e := d.Decode(&extra); e != io.EOF {
		return domain.Fail("invalid_json", "Ожидается один JSON-объект")
	}

	return nil
}

func Revision(v *int64) (int64, error) {
	if v == nil || *v < 0 {
		return 0, domain.Invalid("expected_revision", "Нужна актуальная версия записи")
	}

	return *v, nil
}
