package handler

import (
	"errors"
	"forum/internal/model"
	"log"
	"net/http"
	"strings"

	"github.com/markusnieminen1/basic-auth/domain/sharedmodels"
	authhandlers "github.com/markusnieminen1/basic-auth/handlers"
	authService "github.com/markusnieminen1/basic-auth/service"
)

type LoginView struct {
	BaseData
	Data  model.LoginUser
	Error string
}

// HandleLoginPage renders the login page or redirects if already authenticated.
func (h *Handler) HandleLoginPage(w http.ResponseWriter, r *http.Request) {
	if authhandlers.UserID(r) != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	h.Render(w, http.StatusOK, "login", &LoginView{})
}

// HandleLoginSubmit processes the login form submission.
func (h *Handler) HandleLoginSubmit(w http.ResponseWriter, r *http.Request) {

	if err := r.ParseForm(); err != nil {
		h.RenderError(w, http.StatusBadRequest, "Invalid form data")
		return
	}

	email := strings.TrimSpace(r.PostFormValue("email"))
	password := r.PostFormValue("password")

	data := &LoginView{Data: model.LoginUser{Email: email}}

	if email == "" || password == "" {
		data.Error = "Email and password are required"
		h.Render(w, http.StatusBadRequest, "login", data)
		return
	}

	authCookies, err := h.auth.AuthenticationService.Login(r.Context(),
		sharedmodels.LoginInput{Email: email, Password: password})

	if err != nil {
		if errors.Is(err, authService.ErrInvalidCredentials) {
			data.Error = "Invalid email/password combination"
			h.Render(w, http.StatusUnauthorized, "login", data)
			return
		}

		log.Printf("Error: failed to log in user: %v", err)
		h.RenderError(w, http.StatusInternalServerError, "Please try again later")
		return
	}

	if authCookies.AccessToken != nil {
		http.SetCookie(w, authCookies.AccessToken)
	}

	if authCookies.RefreshToken != nil {
		http.SetCookie(w, authCookies.RefreshToken)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
