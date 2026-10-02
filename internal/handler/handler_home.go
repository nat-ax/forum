package handler

import (
	"forum/internal/model"
	"log"
	"net/http"
)

type HomeView struct {
	BaseData
	Categories []model.Category
	Posts      []model.Post
}

func (h *Handler) HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.RenderError(w, http.StatusNotFound, "Page not found")
		return
	}

	categories, err := h.service.Category.GetAll(r.Context())
	if err != nil {
		log.Printf("Error: failed to get home page data: %v", err)
		h.RenderError(w, http.StatusInternalServerError, "Please try again later")
		return
	}

	posts, err := h.service.Post.GetAll(r.Context())
	if err != nil {
		log.Printf("Error: failed to get home page data: %v", err)
		h.RenderError(w, http.StatusInternalServerError, "Please try again later")
		return
	}

	data := &HomeView{
		Categories: categories,
		Posts:      posts,
	}

	h.Render(w, http.StatusOK, "home", data)
}
