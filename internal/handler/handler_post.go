package handler 

import (
	"net/http"
	"encoding/json"
	"strconv"
	"fmt"

	"forum/internal/model"
)


func(h *Handler) HandleCreatePost(w http.ResponseWriter, r *http.Request) {
	
	var req model.PostReq

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		// TODO: implement error
		return 
	}

	newPost, err := h.postService.CreatePost(r.Context(), req)
	if err != nil {
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(newPost)
}

func(h *Handler) HandleGetPostByID(w http.ResponseWriter, r *http.Request) {

	query := r.PathValue("id")
	id, err := strconv.Atoi(query)
	if err != nil || id < 1 {
		fmt.Println(err)
		// TODO: implement error
		return
	}
	
	post, err := h.postService.GetPostByID(r.Context(), id)
	if err != nil {
		fmt.Println(err)
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(post)
	
}

func(h *Handler) HandleGetAllPosts(w http.ResponseWriter, r *http.Request) {
	
	posts, err := h.postService.GetAllPosts(r.Context())
	if err != nil {
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(posts)

}

func(h *Handler) HandlePatchPost(w http.ResponseWriter, r *http.Request) {
	
	query := r.PathValue("id")
	id, err := strconv.Atoi(query)
	if err != nil || id < 1 {

		// TODO: implement error
		return 
	}

	var req model.PostPatchReq
	json.NewDecoder(r.Body).Decode(&req)

	post, err := h.postService.PatchPost(r.Context(), req, id)
	if err != nil {
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(post)
	
}

func(h *Handler) HandleDeletePost(w http.ResponseWriter, r *http.Request) {

	query := r.PathValue("id") 
	id, err := strconv.Atoi(query)
	if err != nil || id < 1 {
		// TODO: implement error
		return
	}

	title, err := h.postService.DeletePost(r.Context(), id)
	if err != nil {
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(title)	
}

