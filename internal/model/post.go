package model

import "time"

type Post struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	SubTitle  string    `json:"sub_title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type PostReq struct {
	Title    string `json:"title"`
	SubTitle string `json:"sub_title"`
	Content  string `json:"content"`
}

type PostPatchReq struct {
	Title    *string `json:"title"`
	SubTitle *string `json:"sub_title"`
	Content  *string `json:"content"`
}
