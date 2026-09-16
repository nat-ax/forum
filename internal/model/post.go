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
	Title    string `json:"title" validate:"required,min=3,max=300"`
	SubTitle string `json:"sub_title" validate:"min=3,max=300"`
	Content  string `json:"content" validate:"required,min=3,max=40000"`
}

type PostPatchReq struct {
	Title    *string `json:"title" validate:"omitempty,min=3,max=300"`
	SubTitle *string `json:"sub_title" validate:"omitempty,min=3,max=300"`
	Content  *string `json:"content" validate:"omitempty,min=3,max=40000"`
}
