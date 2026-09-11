package model

type Post struct {
	ID			int 	`json:"id"`
	Title 		string 	`json:"title"`
	SubTitle 	string 	`json:"sub_title"`
	Text		string 	`json:"text"`
	Likes		int 	`json:"likes"`
}

type PostReq struct {
	Title 		string 	`json:"title"`
	SubTitle 	string 	`json:"sub_title"`
	Text		string 	`json:"text"`
	Likes		int 	`json:"likes"`
}

// likes can't be PATCHED
type PostPatchReq struct {
	Title 		*string 	`json:"title"`
	SubTitle 	*string 	`json:"sub_title"`
	Text		*string 	`json:"text"`
}
