package presenter

import (
	"time"

	"github.com/google/uuid"
	"github.com/janghanul090801/GitByeo/entity"
)

type RootCommunity struct {
	ID        uuid.UUID `json:"id"`
	Language  string    `json:"language"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SubCommunity struct {
	ID        uuid.UUID `json:"id"`
	Subject   string    `json:"subject"`
	Language  string    `json:"language"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Post struct {
	ID        uuid.UUID `json:"id"`
	Content   string    `json:"content"`
	Author    User      `json:"author"`
	Comments  []Comment `json:"comments,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Comment struct {
	ID        uuid.UUID `json:"id"`
	Content   string    `json:"content"`
	Author    User      `json:"author"`
	Replies   []Comment `json:"replies,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToRootCommunityResponse(e *entity.RootCommunity) RootCommunity {
	return RootCommunity{
		ID:        e.ID,
		Language:  e.Language,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func ToSubCommunityResponse(e *entity.SubCommunity) SubCommunity {
	lang := ""
	if e.Edges.RootCommunity != nil {
		lang = e.Edges.RootCommunity.Language
	}

	return SubCommunity{
		ID:        e.ID,
		Subject:   e.Subject,
		Language:  lang,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func ToPostResponse(e *entity.Post) Post {
	var author User
	if e.Edges.Author != nil {
		author = ToResponse(&entity.User{User: *e.Edges.Author})
	}

	comments := make([]Comment, 0)
	if e.Edges.Comments != nil && len(e.Edges.Comments) > 0 {
		comments = make([]Comment, len(e.Edges.Comments))
		for i, c := range e.Edges.Comments {
			comments[i] = ToCommentResponse(&entity.Comment{Comment: *c})
		}
	}

	return Post{
		ID:        e.ID,
		Content:   e.Content,
		Author:    author,
		Comments:  comments,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func ToCommentResponse(e *entity.Comment) Comment {
	var author User
	if e.Edges.Author != nil {
		author = ToResponse(&entity.User{User: *e.Edges.Author})
	}

	replies := make([]Comment, 0)
	if e.Edges.Replies != nil && len(e.Edges.Replies) > 0 {
		replies = make([]Comment, len(e.Edges.Replies))
		for i, r := range e.Edges.Replies {
			replies[i] = ToCommentResponse(&entity.Comment{Comment: *r})
		}
	}

	return Comment{
		ID:        e.ID,
		Content:   e.Content,
		Author:    author,
		Replies:   replies,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}
