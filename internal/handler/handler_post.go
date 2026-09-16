package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"forum/internal/model"
)

func (h *Handler) HandleCreatePost(w http.ResponseWriter, r *http.Request) {

	var req model.PostReq

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		log.Println(err)
		// TODO: implement error
		return
	}

	if err := h.validate.Struct(req); err != nil {
		log.Println(err)
		return
	}

	newPost, err := h.postService.CreatePost(r.Context(), req)
	if err != nil {
		log.Println(err)
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(newPost)
}

func (h *Handler) HandleGetPostByID(w http.ResponseWriter, r *http.Request) {

	query := r.PathValue("id")
	id, err := strconv.Atoi(query)
	if err != nil || id < 1 {
		log.Println(err)
		// TODO: implement error
		return
	}

	post, err := h.postService.GetPostByID(r.Context(), id)
	if err != nil {
		log.Println(err)
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(post)

}

func (h *Handler) HandleGetAllPosts(w http.ResponseWriter, r *http.Request) {

	posts, err := h.postService.GetAllPosts(r.Context())
	if err != nil {
		log.Println(err)
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(posts)

}

func (h *Handler) HandlePatchPost(w http.ResponseWriter, r *http.Request) {

	query := r.PathValue("id")
	id, err := strconv.Atoi(query)
	if err != nil || id < 1 {
		log.Println(err)
		// TODO: implement error
		return
	}

	var req model.PostPatchReq
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		log.Println(err)
		// TODO: implement error
		return
	}

	if err := h.validate.Struct(req); err != nil {
		log.Println(err)
		return
	}

	post, err := h.postService.PatchPost(r.Context(), req, id)
	if err != nil {
		log.Println(err)
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(post)

}

func (h *Handler) HandleDeletePost(w http.ResponseWriter, r *http.Request) {

	query := r.PathValue("id")
	id, err := strconv.Atoi(query)
	if err != nil || id < 1 {
		log.Println(err)
		// TODO: implement error
		return
	}

	title, err := h.postService.DeletePost(r.Context(), id)
	if err != nil {
		log.Println(err)
		// TODO: implement error
		return
	}

	json.NewEncoder(w).Encode(title)
}
