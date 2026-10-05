package server

import (
	"forum/internal/handler"
	"net/http"
)

func Router(h *handler.Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", h.HandleHome)

	mux.HandleFunc("GET /register", h.HandleRegisterPage)
	mux.HandleFunc("POST /register", h.HandleRegisterSubmit)

	return mux
}
