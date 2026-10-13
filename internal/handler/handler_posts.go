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
	// TODO: Update when Auth&Session is ready
	var userID int64
	if cookie, err := r.Cookie("session_token"); err == nil {
		if ownerID, err := strconv.ParseInt(cookie.Value, 10, 64); err == nil && ownerID > 0 {
			userID = ownerID
		}
	}

	query := r.URL.Query()
	var categoryID int64
	if query.Has("category") {
		id, err := strconv.ParseInt(query.Get("category"), 10, 64)
		if err != nil || id <= 0 {
			h.RenderError(w, http.StatusBadRequest, "Invalid category")
			return
		}
		categoryID = id
	}

	var selectedCategory *model.Category
	if categoryID > 0 {
		category, err := h.service.Category.GetByID(r.Context(), categoryID)
		if err != nil {
			h.renderPostsError(w, err)
			return
		}
		selectedCategory = &category
	}
	categories, err := h.service.Category.GetAll(r.Context())
	if err != nil {
		h.renderPostsError(w, err)
		return
	}
	posts, err := h.service.Post.GetAll(r.Context())
	if err != nil {
		h.renderPostsError(w, err)
		return
	}
	data := &PostsView{
		BaseData:         BaseData{OwnerID: userID},
		Categories:       categories,
		SelectedCategory: selectedCategory,
		Posts:            posts,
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
