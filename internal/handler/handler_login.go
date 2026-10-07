package handler

import (
	"errors"
	"forum/internal/model"
	"forum/internal/service"
	"log"
	"net/http"
	"strconv"
)

type LoginView struct {
	BaseData
	Data  model.LoginUser
	Error string
}

// HandleLoginPage renders the login page or redirects if already authenticated.
func (h *Handler) HandleLoginPage(w http.ResponseWriter, r *http.Request) {
	// TODO: Update when Auth&Session is ready
	if cookie, err := r.Cookie("session_token"); err == nil {
		if ownerID, err := strconv.ParseInt(cookie.Value, 10, 64); err == nil && ownerID > 0 {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}
	h.Render(w, http.StatusOK, "login", &LoginView{})
}

// HandleLoginPage processes the login form submission.
func (h *Handler) HandleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.RenderError(w, http.StatusBadRequest, "Invalid form data")
		return
	}

	data := &LoginView{
		Data: model.LoginUser{
			Email: r.PostFormValue("email"),
		},
	}

	user, err := h.service.User.GetByEmail(r.Context(), data.Data.Email)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			data.Error = "Invalid email"
			h.Render(w, http.StatusBadRequest, "login", data)
			return
		case errors.Is(err, service.ErrNotFound):
			data.Error = "Invalid email"
			h.Render(w, http.StatusBadRequest, "login", data)
			return
		default:
			log.Printf("Error: failed to retrieve user by email %s: %v", data.Data.Email, err)
			h.RenderError(w, http.StatusInternalServerError, "Please try again later")
			return
		}
	}

	// TODO: Update when Auth&Session is ready
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    strconv.FormatInt(user.ID, 10),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
