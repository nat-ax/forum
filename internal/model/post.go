package model

import "time"

type Post struct {
	ID        int64
	Title     string
	Content   string
	CreatedAt time.Time
}

type PostReq struct {
	Title       string
	Content     string
	CategoryIDs []int
}

type PostPatchReq struct {
	Title       *string
	Content     *string
	CategoryIDs []int
}
