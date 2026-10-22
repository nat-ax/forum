package handler

import (
	"errors"
	"forum/internal/model"
	"forum/internal/service"
	"net/http"
	"strconv"
)

type ProfileView struct {
	BaseData
	User      model.UserProfile
	Posts     []model.Post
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

	posts, err := h.service.Post.GetByUserID(r.Context(), id)
	if err != nil {
		h.RenderError(w, http.StatusInternalServerError, "Please try again later")
		return
	}

	baseData := h.baseData(r)

	templateName := "profile"
	var favorites []model.Post
	if id == baseData.OwnerID && baseData.OwnerID > 0 {
		templateName = "owner"
		favorites, err = h.service.Favorite.GetPosts(r.Context(), id, 0, "date-desc", 0)
		if err != nil {
			h.renderFavoriteError(w, err)
			return
		}
	}

	h.Render(w, http.StatusOK, templateName, &ProfileView{
		BaseData:  baseData,
		Favorites: favorites,
		User: model.UserProfile{
			Email:     data.Email,
			Username:  data.Username,
			CreatedAt: data.CreatedAt.Format("2 January 2006"),
		},
		Posts: posts,
	})
}
