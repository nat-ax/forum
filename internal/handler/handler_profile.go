package handler

import (
	"errors"
	"forum/internal/model"
	"forum/internal/service"
	"net/http"
	"strconv"

	authhandlers "github.com/markusnieminen1/goauth/handlers"
)

type ProfileView struct {
	BaseData
	Data      model.UserProfile
	Favorites []model.Post
}

// HandleProfilePage renders user's profile page.
func (h *Handler) HandleProfilePage(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.RenderError(w, http.StatusNotFound, "User not found")
		return
	}

	data, err := h.service.User.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrInternal) {
			h.RenderError(w, http.StatusInternalServerError, "Please try again later")
			return
		}

		h.RenderError(w, http.StatusNotFound, "User not found")
		return
	}

	var baseData BaseData

	if userID := authhandlers.UserID(r); userID != nil {
		// Logged in
		baseData.OwnerID = *userID

	}

	templateName := "profile"
	var favorites []model.Post
	if id == baseData.OwnerID && baseData.OwnerID > 0 {
		templateName = "owner"
		favorites, err = h.service.Favorite.GetPosts(r.Context(), id, 0, "date-desc")
		if err != nil {
			h.renderFavoriteError(w, err)
			return
		}
	}

	h.Render(w, http.StatusOK, templateName, &ProfileView{
		BaseData:  baseData,
		Favorites: favorites,
		Data: model.UserProfile{
			Email:     data.Email,
			Username:  data.Username,
			CreatedAt: data.CreatedAt.Format("2 January 2006"),
		}})
}
