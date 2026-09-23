package model

import "time"

type Comment struct {
	ID        int64
	PostID    int
	Content   string
	CreatedAt time.Time
}

type CommentReq struct {
	Content string 
}

type CommentPatchReq struct {
	Content *string 
}

