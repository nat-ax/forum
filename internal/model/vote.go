package model

// VoteSummary includes total reactions and the current user's vote (0 means none).
type VoteSummary struct {
	Likes    int64
	Dislikes int64
	UserVote int
}
