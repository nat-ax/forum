package handler

import (
	"errors"
	"forum/internal/model"
	"forum/internal/service"
	"log"
	"net/http"
	"strconv"
)

type PostsView struct {
	BaseData
	Categories       []model.Category
	SelectedCategory *model.Category
	SelectedSort     string
	SelectedScope    string
	Posts            []model.Post
	PostVotes        map[int64]model.VoteSummary
}

type PostView struct {
	BaseData
	Post         model.Post
	Comments     []*model.Comment
	PostVotes    model.VoteSummary
	CommentVotes map[int64]model.VoteSummary
	IsFavorite   bool
}

type commentTemplateData struct {
	Comment *model.Comment
	View    *PostView
}

func newCommentTemplateData(comment *model.Comment, view *PostView) commentTemplateData {
	return commentTemplateData{Comment: comment, View: view}
}

func countComments(comments []*model.Comment) int {
	total := 0
	for _, comment := range comments {
		if comment == nil {
			continue
		}
		total++
		total += countComments(comment.Replies)
	}
	return total
}

// HandlePosts renders a post detail when an ID is provided, or the posts list.
func (h *Handler) HandlePosts(w http.ResponseWriter, r *http.Request) {
	baseData := h.baseData(r)

	query := r.URL.Query()
	var postID int64
	if query.Has("id") {
		id, err := strconv.ParseInt(query.Get("id"), 10, 64)
		if err != nil || id <= 0 {
			h.RenderError(w, http.StatusBadRequest, "Invalid post")
			return
		}
		postID = id
	}
	var categoryID int64
	if query.Has("category") && query.Get("category") != "all" {
		id, err := strconv.ParseInt(query.Get("category"), 10, 64)
		if err != nil || id <= 0 {
			h.RenderError(w, http.StatusBadRequest, "Invalid category")
			return
		}
		categoryID = id
	}

	scope := query.Get("scope")
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "favorites" && scope != "liked" && scope != "created" {
		h.RenderError(w, http.StatusBadRequest, "Invalid posts filter")
		return
	}
	if scope != "all" && postID == 0 && baseData.OwnerID == 0 {
		h.RenderError(w, http.StatusUnauthorized, "Please sign in to use this posts filter.")
		return
	}

	if postID > 0 {
		post, err := h.service.Post.GetByID(r.Context(), postID)
		if err != nil {
			h.renderPostsError(w, err)
			return
		}
		comments, err := h.service.Comment.GetByPostID(r.Context(), postID)
		if err != nil {
			h.renderPostsError(w, err)
			return
		}
		postVotes, err := h.service.Vote.PostSummaries(r.Context(), baseData.OwnerID, postID)
		if err != nil {
			h.renderPostsError(w, err)
			return
		}
		commentVotes, err := h.service.Vote.CommentSummaries(r.Context(), baseData.OwnerID, postID)
		if err != nil {
			h.renderPostsError(w, err)
			return
		}
		isFavorite, err := h.service.Favorite.Contains(r.Context(), baseData.OwnerID, postID)
		if err != nil {
			h.renderFavoriteError(w, err)
			return
		}
		h.Render(w, http.StatusOK, "postpage", &PostView{
			BaseData:     baseData,
			Post:         post,
			Comments:     comments,
			PostVotes:    postVotes[postID],
			CommentVotes: commentVotes,
			IsFavorite:   isFavorite,
		})
		return
	}

	var selectedCategory *model.Category
	if categoryID > 0 {
		category, err := h.service.Category.GetByID(r.Context(), categoryID)
		if err != nil {
			h.renderPostsError(w, err)
			return
		}
		selectedCategory = &category
	}
	categories, err := h.service.Category.GetAll(r.Context())
	if err != nil {
		h.renderPostsError(w, err)
		return
	}

	sort := query.Get("sort")
	switch sort {
	case "date-asc", "rating-desc", "rating-asc":
	default:
		sort = "date-desc"
	}

	var posts []model.Post
	if scope == "favorites" {
		posts, err = h.service.Favorite.GetPosts(r.Context(), baseData.OwnerID, categoryID, sort)
	} else if scope == "liked" {
		posts, err = h.service.Post.GetLiked(r.Context(), baseData.OwnerID, categoryID, sort)
	} else if scope == "created" {
		posts, err = h.service.Post.GetCreated(r.Context(), baseData.OwnerID, categoryID, sort)
	} else if selectedCategory != nil {
		posts, err = h.service.Post.GetByCategory(r.Context(), categoryID, sort)
	} else {
		posts, err = h.service.Post.GetAll(r.Context(), sort)
	}
	if err != nil {
		if scope == "favorites" {
			h.renderFavoriteError(w, err)
		} else {
			h.renderPostsError(w, err)
		}
		return
	}
	postVotes, err := h.service.Vote.PostSummaries(r.Context(), baseData.OwnerID, 0)
	if err != nil {
		h.renderPostsError(w, err)
		return
	}
	data := &PostsView{
		BaseData:         baseData,
		Categories:       categories,
		SelectedCategory: selectedCategory,
		SelectedSort:     sort,
		SelectedScope:    scope,
		Posts:            posts,
		PostVotes:        postVotes,
	}

	h.Render(w, http.StatusOK, "posts", data)
}

func (h *Handler) renderPostsError(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrNotFound) {
		h.RenderError(w, http.StatusNotFound, "Page not found")
		return
	}
	log.Printf("Error: failed to get posts page data: %v", err)
	h.RenderError(w, http.StatusInternalServerError, "Please try again later")
}
