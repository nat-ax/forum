package handler

import (
	"net/http"
	"time"
)

// HandleLogout clears the session cookie and redirects to the homepage.
func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	// TODO: Update when Auth&Sessions feature is ready
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
