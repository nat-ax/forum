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

type PostView struct {
	BaseData
	Post     model.Post
	Comments []model.Comment
}

// HandlePosts renders a post detail when an ID is provided, or the posts list.
func (h *Handler) HandlePosts(w http.ResponseWriter, r *http.Request) {
<<<<<<< HEAD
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
=======
	if rawID, exists := r.URL.Query()["id"]; exists {
		id, err := strconv.ParseInt(rawID[0], 10, 64)
		if err != nil || id <= 0 {
			h.RenderError(w, http.StatusBadRequest, "Invalid post")
			return
		}
		post, err := h.service.Post.GetByID(r.Context(), id)
>>>>>>> 0b94727 (feat: initialize post page)
		if err != nil {
			h.renderPostsError(w, err)
			return
		}
<<<<<<< HEAD
		selectedCategory = &category
	}
=======
		comments, err := h.service.Comment.GetByPostID(r.Context(), id)
		if err != nil {
			h.renderPostsError(w, err)
			return
		}
		h.Render(w, http.StatusOK, "post", &PostView{Post: post, Comments: comments})
		return
	}

>>>>>>> 0b94727 (feat: initialize post page)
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
