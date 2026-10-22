package model

import "time"

type Comment struct {
	ID              int64
	PostID          int64
	UserID          int64
	ParentID        *int64
	Author          string
	ReplyToUsername string
	Content         string
	CreatedAt       time.Time
	Replies         []*Comment
}

type CommentReq struct {
	Content  string
	ParentID *int64
	UserID   int64
}

type CommentPatchReq struct {
	Content *string
}
