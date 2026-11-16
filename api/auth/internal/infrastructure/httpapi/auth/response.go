package auth

import (
	"net/http"
	"time"

	"bugtracker/auth/internal/application/dto"
)

func (s *Handler) authReply(w http.ResponseWriter, r *http.Request, status int, v dto.AuthResult, e error) {
	if e == nil {
		http.SetCookie(w, &http.Cookie{
			Name:     "bugtracker_refresh",
			Value:    v.RefreshToken,
			Path:     "/api/v1/auth",
			HttpOnly: true,
			Secure:   s.Config.CookieSecure,
			SameSite: http.SameSiteLaxMode,
			Expires:  v.RefreshExpiresAt,
			MaxAge:   int(time.Until(v.RefreshExpiresAt).Seconds()),
		})
	}

	s.Reply(w, r, status, v, e)
}
