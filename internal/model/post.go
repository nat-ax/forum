package model

import "time"

type Post struct {
	ID        int
	Title     string
	Content   string
	CreatedAt time.Time
}

type PostReq struct {
	Title   string 
	Content string
}

type PostPatchReq struct {
	Title   *string 
	Content *string
}
