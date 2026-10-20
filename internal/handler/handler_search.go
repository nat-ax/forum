package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"forum/internal/model"
	"forum/internal/service"

	authhandlers "github.com/markusnieminen1/goauth/handlers"
)

type SearchView struct {
	BaseData
	Query    string
	Searched bool
	Posts    []model.Post
	Error    string
}

// HandleSearch renders the search form and title matches from the existing search service.
func (h *Handler) HandleSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	data := &SearchView{
		Query:    strings.TrimSpace(query.Get("q")),
		Searched: query.Has("q"),
	}
	if userID := authhandlers.UserID(r); userID != nil && *userID > 0 {
		data.OwnerID = *userID
	}
	if !data.Searched {
		h.Render(w, http.StatusOK, "search", data)
		return
	}

	posts, err := h.service.Post.Search(r.Context(), data.Query)
	if err != nil {
		status := http.StatusInternalServerError
		data.Error = "Search is unavailable right now. Please try again later."
		if errors.Is(err, service.ErrInvalidInput) {
			status = http.StatusBadRequest
			if data.Query == "" {
				data.Error = "Enter a keyword to search post titles."
			} else {
				data.Error = "Your search is too long. Please use a shorter keyword."
			}
		} else {
			log.Printf("Error: failed to search posts: %v", err)
		}
		h.Render(w, status, "search", data)
		return
	}

	data.Posts = posts
	h.Render(w, http.StatusOK, "search", data)
}
