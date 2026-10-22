package handler

import (
	"forum/internal/model"
	"log"
	"net/http"
)

type HomeView struct {
	BaseData
	Categories []model.Category
}

// HandleHome fetches all available categories and renders the forum homepage.
// If category retrieval fails, it logs the error and returns a 500 Internal Server Error.
func (h *Handler) HandleHome(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.Category.GetAll(r.Context())
	if err != nil {
		log.Printf("Error: failed to get home page data: %v", err)
		h.RenderError(w, http.StatusInternalServerError, "Please try again later")
		return
	}

	data := &HomeView{
		BaseData:   h.baseData(r),
		Categories: categories,
	}

	h.Render(w, http.StatusOK, "home", data)
}
