package handler

import (
	"errors"
	"forum/internal/model"
	"forum/internal/service"
	"log"
	"net/http"
	"strconv"
)

type PostsView struct {
	BaseData
	Categories       []model.Category
	SelectedCategory *model.Category
	Posts            []model.Post
}

// HandlePosts renders the posts list with an optional category heading.
func (h *Handler) HandlePosts(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.Category.GetAll(r.Context())
	if err != nil {
		h.renderPostsError(w, err)
		return
	}
	data := &PostsView{Categories: categories}
	if rawID, exists := r.URL.Query()["category"]; exists {
		id, err := strconv.ParseInt(rawID[0], 10, 64)
		if err != nil || id <= 0 {
			h.RenderError(w, http.StatusBadRequest, "Invalid category")
			return
		}
		category, err := h.service.Category.GetByID(r.Context(), id)
		if err != nil {
			h.renderPostsError(w, err)
			return
		}
		data.SelectedCategory = &category
	}
	data.Posts, err = h.service.Post.GetAll(r.Context())
	if err != nil {
		h.renderPostsError(w, err)
		return
	}
	h.Render(w, http.StatusOK, "posts", data)
}

func (h *Handler) renderPostsError(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrNotFound) {
		h.RenderError(w, http.StatusNotFound, "Page not found")
		return
	}
	log.Printf("Error: failed to get posts page data: %v", err)
	h.RenderError(w, http.StatusInternalServerError, "Please try again later")
}
