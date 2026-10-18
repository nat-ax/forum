package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"forum/internal/service"
)

// HandleFavorite toggles the current user's saved post, then returns to its detail page.
func (h *Handler) HandleFavorite(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || postID <= 0 {
		h.RenderError(w, http.StatusBadRequest, "Invalid post")
		return
	}
	if err := h.service.Favorite.Toggle(r.Context(), postBaseData(r).OwnerID, postID); err != nil {
		h.renderFavoriteError(w, err)
		return
	}
	http.Redirect(w, r, "/posts?id="+strconv.FormatInt(postID, 10), http.StatusSeeOther)
}

func (h *Handler) renderFavoriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrUnauthorized):
		h.RenderError(w, http.StatusUnauthorized, "Please sign in to use favorites.")
	case errors.Is(err, service.ErrInvalidInput):
		h.RenderError(w, http.StatusBadRequest, "Invalid favorite request")
	case errors.Is(err, service.ErrNotFound):
		h.RenderError(w, http.StatusNotFound, "Post not found")
	default:
		log.Printf("Error: favorites request failed: %v", err)
		h.RenderError(w, http.StatusInternalServerError, "Favorites could not be loaded or saved. Please try again.")
	}
}
