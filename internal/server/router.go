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

	return mux
}
