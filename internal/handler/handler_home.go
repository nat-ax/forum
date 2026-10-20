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
