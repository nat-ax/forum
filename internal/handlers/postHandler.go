package handlers 

import (
	"net/http"
	"encoding/json"
	"fmt"

	"forum/internal/service"
	"forum/internal/model"
)

type PostHandler struct {
	Service *service.PostService
}

func(h *PostHandler) handleCreatePost(w http.ResponseWriter, r *http.Request) {
	
	var req model.PostReq

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		return 
	}

	newPost, err := h.Service.CreatePost(r.Context(), req)
	if err != nil {
		return
	}

	fmt.Println(newPost)
	
}

func(h *PostHandler) handleGetPostByID(w http.ResponseWriter, r *http.Request) {
	
}

func(h *PostHandler) handleGetPosts(w http.ResponseWriter, r *http.Request) {
	
}

func(h *PostHandler) handlePatchPost(w http.ResponseWriter, r *http.Request) {
	
}

func(h *PostHandler) handleDeletePost(w http.ResponseWriter, r *http.Request) {
	
}
