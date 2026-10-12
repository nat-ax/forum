package server

import (
	"forum/internal/handler"
	"net/http"
)

func Router(h *handler.Handler) http.Handler {
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./ui/static/"))

	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("GET /{$}", h.HandleHome)
	mux.HandleFunc("GET /posts", h.HandlePosts)
	mux.HandleFunc("GET /posts/new", h.HandleCreatePostPage)
	mux.HandleFunc("POST /posts/new", h.HandleCreatePostSubmit)

	mux.HandleFunc("GET /register", h.HandleRegisterPage)
	mux.HandleFunc("POST /register", h.HandleRegisterSubmit)

	return mux
}
