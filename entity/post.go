package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
)

type Post struct {
	ent.Post
}

func NewPost(name string, context string) *Post {
	return &Post{
		Post: ent.Post{
			Name:    name,
			Context: context,
		},
	}
}
