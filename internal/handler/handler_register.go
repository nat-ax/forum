package handler

import (
	"errors"
	"forum/internal/model"
	"forum/internal/service"
	"log"
	"net/http"
)

type RegisterView struct {
	BaseData
	Data  model.CreateUser
	Error string
}

// HandleRegisterPage renders the registration page.
func (h *Handler) HandleRegisterPage(w http.ResponseWriter, r *http.Request) {
	if h.requestOwnerID(r) != 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	h.Render(w, http.StatusOK, "register", &RegisterView{})
}

// HandleRegisterSubmit processes the registration form submission.
func (h *Handler) HandleRegisterSubmit(w http.ResponseWriter, r *http.Request) {
	if h.requestOwnerID(r) != 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.RenderError(w, http.StatusBadRequest, "Invalid form data")
		return
	}

	input := model.CreateUser{
		Username: r.PostFormValue("username"),
		Email:    r.PostFormValue("email"),
		Password: r.PostFormValue("password"),
	}

	authCookies, err := h.service.User.Create(r.Context(), input)
	if err != nil {
		input.Password = ""
		data := &RegisterView{Data: input}
		switch {
		case errors.Is(err, service.ErrInvalidEmail):
			data.Error = "Invalid email format"
			h.Render(w, http.StatusBadRequest, "register", data)
			return
		case errors.Is(err, service.ErrInvalidUsername):
			data.Error = "Invalid username format"
			h.Render(w, http.StatusBadRequest, "register", data)
			return
		case errors.Is(err, service.ErrInvalidPassword):
			data.Error = "Password does not meet the requirements"
			h.Render(w, http.StatusBadRequest, "register", data)
			return
		case errors.Is(err, service.ErrEmailConflict):
			data.Error = "Email is already taken"
			h.Render(w, http.StatusConflict, "register", data)
			return
		case errors.Is(err, service.ErrUsernameConflict):
			data.Error = "Username is already taken"
			h.Render(w, http.StatusConflict, "register", data)
			return
		case errors.Is(err, service.ErrConflict):
			data.Error = "Username or email is already taken"
			h.Render(w, http.StatusConflict, "register", data)
			return
		default:
			log.Printf("Error: failed to register user: %v", err)
			h.RenderError(w, http.StatusInternalServerError, "Please try again later")
			return
		}
	}

	if authCookies.AccessToken != nil {
		http.SetCookie(w, authCookies.AccessToken)
	}
	if authCookies.RefreshToken != nil {
		http.SetCookie(w, authCookies.RefreshToken)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
