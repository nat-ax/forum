package handler

import (
	"forum/internal/model"
	"log"
	"net/http"
	"strconv"
)

type HomeView struct {
	BaseData
	Categories []model.Category
}

func (h *Handler) HandleHome(w http.ResponseWriter, r *http.Request) {
	// TODO: Update when Auth&Session is ready
	var userID int64
	if cookie, err := r.Cookie("session_token"); err == nil {
		if ownerID, err := strconv.ParseInt(cookie.Value, 10, 64); err == nil && ownerID > 0 {
			userID = ownerID
		}
	}

	categories, err := h.service.Category.GetAll(r.Context())
	if err != nil {
		log.Printf("Error: failed to get home page data: %v", err)
		h.RenderError(w, http.StatusInternalServerError, "Please try again later")
		return
	}

	data := &HomeView{
		BaseData:   BaseData{OwnerID: userID},
		Categories: categories}

	h.Render(w, http.StatusOK, "home", data)
}
