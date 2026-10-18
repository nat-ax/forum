package handler

import (
	"forum/internal/model"
	"log"
	"net/http"

	authhandlers "github.com/markusnieminen1/basic-auth/handlers"
)

type HomeView struct {
	BaseData
	Categories []model.Category
}

func (h *Handler) HandleHome(w http.ResponseWriter, r *http.Request) {

	var userID *int64
	userID = authhandlers.UserID(r)

	categories, err := h.service.Category.GetAll(r.Context())
	if err != nil {
		log.Printf("Error: failed to get home page data: %v", err)
		h.RenderError(w, http.StatusInternalServerError, "Please try again later")
		return
	}

	data := &HomeView{
		BaseData:   BaseData{},
		Categories: categories}

	if userID != nil {
		// Logged in
		data.BaseData.OwnerID = *userID
	}

	h.Render(w, http.StatusOK, "home", data)
}
