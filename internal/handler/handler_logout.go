package handler

import (
	"log"
	"net/http"
)

// HandleLogout revokes the user's active session, clears authentication cookies and redirects to the homepage.
func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	logoutCookies, err := h.auth.AuthenticationService.Logout(r)
	if err != nil {
		log.Printf("Error: failed to log out: %v", err)
		h.RenderError(w, http.StatusInternalServerError, "Please try again later")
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
