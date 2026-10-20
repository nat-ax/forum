package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"forum/internal/service"
)

func (h *Handler) HandlePostVote(w http.ResponseWriter, r *http.Request) {
	h.handleVote(w, r, false)
}

func (h *Handler) HandleCommentVote(w http.ResponseWriter, r *http.Request) {
	h.handleVote(w, r, true)
}

// handleVote accepts only POST form votes and redirects after a successful change.
func (h *Handler) handleVote(w http.ResponseWriter, r *http.Request, comment bool) {
	targetID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || targetID <= 0 {
		h.RenderError(w, http.StatusBadRequest, "Invalid vote target")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil {
		h.RenderError(w, http.StatusBadRequest, "Invalid vote form")
		return
	}
	values := r.PostForm["vote"]
	if len(values) != 1 || (values[0] != "1" && values[0] != "-1") {
		h.RenderError(w, http.StatusBadRequest, "Choose Like or Dislike")
		return
	}
	vote, _ := strconv.Atoi(values[0])
	userID := postBaseData(r).OwnerID
	postID, err := h.service.Vote.Toggle(r.Context(), userID, targetID, vote, comment)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUnauthorized):
			h.RenderError(w, http.StatusUnauthorized, "Please sign in to vote.")
		case errors.Is(err, service.ErrInvalidInput):
			h.RenderError(w, http.StatusBadRequest, "Invalid vote")
		case errors.Is(err, service.ErrNotFound):
			h.RenderError(w, http.StatusNotFound, "Post or comment not found")
		default:
			log.Printf("Error: failed to save vote: %v", err)
			h.RenderError(w, http.StatusInternalServerError, "Your vote could not be saved. Please try again.")
		}
		return
	}
	location := "/posts?id=" + strconv.FormatInt(postID, 10)
	if comment {
		location += "#comment-" + strconv.FormatInt(targetID, 10)
	}
	http.Redirect(w, r, location, http.StatusSeeOther)
}
