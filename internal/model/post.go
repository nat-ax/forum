package model

import "time"

type Post struct {
	ID        int       
	Title     string    
	Content   string   
	CreatedAt time.Time 
}

type PostReq struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
}

type PostPatchReq struct {
	Title    *string `json:"title"`
	Content  *string `json:"content"`
}
