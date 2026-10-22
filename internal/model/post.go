package model

import "time"

type Post struct {
	ID         int64
	UserID     int64
	Author     string
	Title      string
	Content    string
	CreatedAt  time.Time
	Categories []Category
}

type PostReq struct {
	UserID      int64
	Title       string
	Content     string
	CategoryIDs []int64
}

type PostPatchReq struct {
	Title   *string
	Content *string
}
