package handler 

import (
	"net/http"
	"encoding/json"

	"forum/internal/model"
)


func(h *Handler) HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	
	var req model.PostReq

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		return 
	}

	newPost, err := h.postService.CreatePost(r.Context(), req)
	if err != nil {
		return
	}

	json.NewEncoder(w).Encode(newPost)
}

func(h *Handler) handleGetPostByID(w http.ResponseWriter, r *http.Request) {
	
}

func(h *Handler) handleGetPosts(w http.ResponseWriter, r *http.Request) {
	
}

func(h *Handler) handlePatchPost(w http.ResponseWriter, r *http.Request) {
	
}

func(h *Handler) handleDeletePost(w http.ResponseWriter, r *http.Request) {
	
}

