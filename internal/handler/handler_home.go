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
		http.NotFound(w, r)
		return
	}

	d, err := h.service.GetHomeData()
	if err != nil {
		log.Printf("Error: failed to get home page data: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		h.template["error500"].ExecuteTemplate(w, "layout", nil)
		return
	}

	data := &HomeView{
		HomeData: d,
	}

	h.Render(w, "home", data)
}
