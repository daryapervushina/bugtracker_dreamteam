package files

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"bugtracker/tracker/internal/application"
	"bugtracker/tracker/internal/domain"
	"bugtracker/tracker/internal/infrastructure/httpapi/transport"
)

func (s *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	if _, e := s.App.GetProject.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "projectID")); e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, application.MaxFileSize+1024*1024)
	reader, e := r.MultipartReader()
	if e != nil {
		s.Reply(w, r, 0, nil, domain.Invalid("file", "Нужен multipart/form-data"))
		return
	}

	part, e := reader.NextPart()
	if e != nil || part.FormName() != "file" || part.FileName() == "" {
		s.Reply(w, r, 0, nil, domain.Invalid("file", "Нужен один файл в поле file"))
		return
	}
	defer part.Close()

	f, e := os.CreateTemp("", "bugtracker-upload-*")
	if e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}
	defer os.Remove(f.Name())
	defer f.Close()

	n, e := io.Copy(f, io.LimitReader(part, application.MaxFileSize+1))
	if e != nil {
		s.Reply(w, r, 0, nil, domain.Invalid("file", "Не удалось прочитать файл"))
		return
	}

	if n > application.MaxFileSize {
		s.Reply(w, r, 0, nil, domain.Invalid("file", "Файл больше 20 MiB"))
		return
	}

	if _, e = reader.NextPart(); e != io.EOF {
		s.Reply(w, r, 0, nil, domain.Invalid("file", "Ожидается ровно один файл"))
		return
	}

	media, ok := application.FileTypes[strings.ToLower(filepath.Ext(part.FileName()))]
	if !ok {
		s.Reply(w, r, 0, nil, domain.Invalid("file", "Неподдерживаемое расширение"))
		return
	}

	if _, e = f.Seek(0, io.SeekStart); e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	head := make([]byte, 512)
	count, _ := f.Read(head)
	head = head[:count]

	if strings.HasPrefix(media, "image/") {
		if http.DetectContentType(head) != media {
			s.Reply(w, r, 0, nil, domain.Invalid("file", "Содержимое не соответствует изображению"))
			return
		}
	} else {
		if _, e = f.Seek(0, io.SeekStart); e != nil {
			s.Reply(w, r, 0, nil, e)
			return
		}

		content, err := io.ReadAll(f)
		if err != nil {
			s.Reply(w, r, 0, nil, err)
			return
		}

		if !utf8.Valid(content) || bytes.IndexByte(content, 0) >= 0 {
			s.Reply(w, r, 0, nil, domain.Invalid("file", "Ожидается текст UTF-8"))
			return
		}
	}

	if _, e = f.Seek(0, io.SeekStart); e != nil {
		s.Reply(w, r, 0, nil, e)
		return
	}

	v, e := s.App.UploadFile.Execute(r.Context(), transport.Principal(r), transport.Param(r, "teamID"), transport.Param(r, "projectID"), part.FileName(), media, n, f)

	s.Reply(w, r, 201, v, e)
}
