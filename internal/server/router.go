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
	crossOrigin := http.NewCrossOriginProtection()
	mux.Handle("POST /posts/{id}/vote", crossOrigin.Handler(http.HandlerFunc(h.HandlePostVote)))
	mux.Handle("POST /comments/{id}/vote", crossOrigin.Handler(http.HandlerFunc(h.HandleCommentVote)))
	mux.Handle("POST /posts/{id}/favorite", crossOrigin.Handler(http.HandlerFunc(h.HandleFavorite)))

	mux.HandleFunc("GET /register", h.HandleRegisterPage)
	mux.HandleFunc("POST /register", h.HandleRegisterSubmit)

	mux.HandleFunc("GET /login", h.HandleLoginPage)
	mux.HandleFunc("POST /login", h.HandleLoginSubmit)

	mux.HandleFunc("POST /logout", h.HandleLogout)

	mux.HandleFunc("GET /user/{id}", h.HandleProfilePage)

	return mux
}
