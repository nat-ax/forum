package handler

import (
	"errors"
	"forum/internal/model"
	"forum/internal/service"
	"log"
	"net/http"
	"strconv"
)

// HandleCreateComment creates either a top-level comment or a reply.
func (h *Handler) HandleCreateComment(w http.ResponseWriter, r *http.Request) {
	if h.requestOwnerID(r) == 0 {
		h.RenderError(w, http.StatusUnauthorized, "Please sign in to leave a comment.")
		return
	}

	postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || postID <= 0 {
		h.RenderError(w, http.StatusBadRequest, "Invalid post")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			h.RenderError(w, http.StatusRequestEntityTooLarge, "Your comment is too large. Please shorten it.")
			return
		}
		h.RenderError(w, http.StatusBadRequest, "Invalid comment form")
		return
	}

	input := model.CommentReq{
		Content: r.PostFormValue("content"),
		UserID:  h.requestOwnerID(r),
	}
	if parentValue := r.PostFormValue("parent_id"); parentValue != "" {
		parentID, err := strconv.ParseInt(parentValue, 10, 64)
		if err != nil || parentID <= 0 {
			h.RenderError(w, http.StatusBadRequest, "Invalid parent comment")
			return
		}
		input.ParentID = &parentID
	}

	comment, err := h.service.Comment.Create(r.Context(), input, postID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			h.RenderError(w, http.StatusBadRequest, "Please enter a comment no longer than 35,000 characters.")
		case errors.Is(err, service.ErrNotFound):
			h.RenderError(w, http.StatusNotFound, "Post or parent comment not found")
		default:
			log.Printf("Error: failed to create comment: %v", err)
			h.RenderError(w, http.StatusInternalServerError, "Your comment could not be saved. Please try again.")
		}
		return
	}

	location := "/posts?id=" + strconv.FormatInt(postID, 10) + "#comment-" + strconv.FormatInt(comment.ID, 10)
	http.Redirect(w, r, location, http.StatusSeeOther)
}
