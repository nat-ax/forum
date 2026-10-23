package model

import "time"

type Post struct {
	ID           int64
	UserID       int64
	Author       string
	Title        string
	Content      string
	CreatedAt    time.Time
	CommentCount int64
	Categories   []Category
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

type Pagination struct {
	PageNum     int64
	From, To    int64 // 1-based, inclusive; both 0 when the page is empty
	HasPrevious bool
	HasNext     bool
	PreviousURL string
	NextURL     string
}
