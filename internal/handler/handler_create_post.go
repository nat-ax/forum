package handler

import (
	"errors"
	"forum/internal/model"
	"forum/internal/service"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type CreatePostView struct {
	BaseData
	Data               model.PostReq
	Error              string
	Categories         []model.Category
	SelectedCategories map[int64]bool
}

// HandleCreatePostPage renders the form for a new post.
func (h *Handler) HandleCreatePostPage(w http.ResponseWriter, r *http.Request) {
	if h.requestOwnerID(r) == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	data := &CreatePostView{BaseData: h.baseData(r)}
	h.renderCreatePost(w, r, http.StatusOK, data)
}

// renderCreatePost loads category choices and preserves the draft on validation errors.
func (h *Handler) renderCreatePost(w http.ResponseWriter, r *http.Request, status int, data *CreatePostView) {
	categories, err := h.service.Category.GetAll(r.Context())
	if err != nil {
		h.renderPostsError(w, err)
		return
	}
	data.Categories = categories
	data.SelectedCategories = make(map[int64]bool)
	for _, id := range data.Data.CategoryIDs {
		data.SelectedCategories[id] = true
	}
	h.Render(w, status, "createpost", data)
}

// HandleCreatePostSubmit saves a new post and redirects to its detail page.
func (h *Handler) HandleCreatePostSubmit(w http.ResponseWriter, r *http.Request) {
	if h.requestOwnerID(r) == 0 {
		h.RenderError(w, http.StatusUnauthorized, "Please sign in to create a post.")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
	if err := r.ParseForm(); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			h.RenderError(w, http.StatusRequestEntityTooLarge, "Your post is too large. Please shorten it.")
			return
		}
		h.RenderError(w, http.StatusBadRequest, "Invalid form data")
		return
	}

	input := model.PostReq{
		UserID:  h.requestOwnerID(r),
		Title:   strings.TrimSpace(r.PostFormValue("title")),
		Content: r.PostFormValue("content"),
	}
	invalidCategory := false
	for _, value := range r.PostForm["categories"] {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			invalidCategory = true
			continue
		}
		input.CategoryIDs = append(input.CategoryIDs, id)
	}
	data := &CreatePostView{BaseData: h.baseData(r), Data: input}
	switch {
	case input.Title == "":
		data.Error = "Please enter a title."
	case strings.TrimSpace(input.Content) == "":
		data.Error = "Please enter some content."
	case invalidCategory:
		data.Error = "Please select valid categories."
	case len(input.CategoryIDs) == 0:
		data.Error = "Please select at least one category."
	}
	if data.Error != "" {
		h.renderCreatePost(w, r, http.StatusBadRequest, data)
		return
	}

	post, err := h.service.Post.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, service.ErrUnauthorized) {
			h.RenderError(w, http.StatusUnauthorized, "Please sign in to create a post.")
			return
		}
		if errors.Is(err, service.ErrInvalidCategory) {
			data.Error = "Please select valid categories."
			h.renderCreatePost(w, r, http.StatusBadRequest, data)
			return
		}
		if errors.Is(err, service.ErrInvalidInput) {
			data.Error = "Your post is too long. Please shorten the title or content."
			h.renderCreatePost(w, r, http.StatusBadRequest, data)
			return
		}
		log.Printf("Error: failed to create post: %v", err)
		data.Error = "Your post could not be saved. Please try again."
		h.renderCreatePost(w, r, http.StatusInternalServerError, data)
		return
	}

	http.Redirect(w, r, "/posts?id="+strconv.FormatInt(post.ID, 10), http.StatusSeeOther)
}
