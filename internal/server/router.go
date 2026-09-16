package server

import (
	"forum/internal/handler"
	"net/http"
)

func Router(h *handler.Handler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", h.HandleHome)

	mux.HandleFunc("POST /post", h.HandleCreatePost)
	mux.HandleFunc("GET /post/{id}", h.HandleGetPostByID)

	return mux
}
