package model

import "time"

type Comment struct {
	ID        int64
	PostID    int64
	ParentID  *int64
	Content   string
	CreatedAt time.Time
	Replies   []*Comment
}

type CommentReq struct {
	Content  string
	ParentID *int64
}

type CommentPatchReq struct {
	Content *string
}
