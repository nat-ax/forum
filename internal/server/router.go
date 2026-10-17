package server

import (
	"forum/internal/handler"
	"net/http"

	authPackage "github.com/markusnieminen1/basic-auth"
)

func Router(h *handler.Handler, authApp *authPackage.App) http.Handler {

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./ui/static/"))

	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.Handle("GET /{$}", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandleHome)))

	mux.Handle("GET /posts", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandlePosts)))
	mux.Handle("GET /posts/new", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandleCreatePostPage)))
	mux.Handle("POST /posts/new", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandleCreatePostSubmit)))

	mux.Handle("GET /register", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandleRegisterPage)))
	mux.Handle("POST /register", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandleRegisterSubmit)))

	mux.Handle("GET /login", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandleLoginPage)))
	mux.Handle("POST /login", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandleLoginSubmit)))

	mux.Handle("POST /logout", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandleLogout)))

	mux.Handle("GET /user/{id}", authApp.Middleware.OptionalAuthRoute(http.HandlerFunc(h.HandleProfilePage)))

	return mux
}
