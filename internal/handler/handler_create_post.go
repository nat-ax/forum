package handler

import (
	"errors"
	"forum/internal/model"
	"forum/internal/service"
	"log"
	"net/http"
	"strconv"
	"strings"

	authhandlers "github.com/markusnieminen1/basic-auth/handlers"
)

type CreatePostView struct {
	BaseData
	Data  model.PostReq
	Error string
}

// HandleCreatePostPage renders the form for a new post.
func (h *Handler) HandleCreatePostPage(w http.ResponseWriter, r *http.Request) {
	var userID *int64
	userID = authhandlers.UserID(r)

	data := &CreatePostView{BaseData: postBaseData(r)}

	if userID != nil {
		// Logged in
		data.BaseData.OwnerID = *userID
	}

	h.Render(w, http.StatusOK, "createpost", &CreatePostView{BaseData: postBaseData(r)})
}

// HandleCreatePostSubmit saves a new post and redirects to its detail page.
func (h *Handler) HandleCreatePostSubmit(w http.ResponseWriter, r *http.Request) {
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
		Title:   strings.TrimSpace(r.PostFormValue("title")),
		Content: r.PostFormValue("content"),
	}
	data := &CreatePostView{BaseData: postBaseData(r), Data: input}
	switch {
	case input.Title == "":
		data.Error = "Please enter a title."
	case strings.TrimSpace(input.Content) == "":
		data.Error = "Please enter some content."
	}
	if data.Error != "" {
		h.Render(w, http.StatusBadRequest, "createpost", data)
		return
	}

	post, err := h.service.Post.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			data.Error = "Your post is too long. Please shorten the title or content."
			h.Render(w, http.StatusBadRequest, "createpost", data)
			return
		}
		log.Printf("Error: failed to create post: %v", err)
		data.Error = "Your post could not be saved. Please try again."
		h.Render(w, http.StatusInternalServerError, "createpost", data)
		return
	}

	http.Redirect(w, r, "/posts?id="+strconv.FormatInt(post.ID, 10), http.StatusSeeOther)
}
