package handler

import (
	"forum/internal/service"
	"log"
	"net/http"
)

type HomeView struct {
	BaseData
	*service.HomeData
}

func (h *Handler) HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.RenderError(w, http.StatusNotFound, "Page not found")
		return
	}

	d, err := h.service.GetHomeData()
	if err != nil {
		log.Printf("Error: failed to get home page data: %v", err)
		h.RenderError(w, http.StatusInternalServerError, "Please try again later")
		return
	}

	data := &HomeView{
		HomeData: d,
	}

	h.Render(w, http.StatusOK, "home", data)
}
