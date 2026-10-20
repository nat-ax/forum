package handler

import (
	"net/http"
)

// HandleLogout clears the session cookie and redirects to the homepage.
func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {

	logoutCookies, err := h.auth.AuthenticationService.Logout(r)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if logoutCookies.AccessToken != nil {
		http.SetCookie(w, logoutCookies.AccessToken)
	}
	if logoutCookies.RefreshToken != nil {
		http.SetCookie(w, logoutCookies.RefreshToken)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
