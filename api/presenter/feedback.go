package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"
)

type Feedback struct {
	ID        entity.ID `json:"id"`
	Content   string    `json:"content"`
	Author    User      `json:"author"`
	Mention   *User     `json:"mention"`
	Parent    *Feedback `json:"parent"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ToFeedbackResponse(f *entity.Feedback) *Feedback {

	var parent *Feedback
	if f.Edges.Parent != nil {
		parent = ToFeedbackResponse(&entity.Feedback{Feedback: *f.Edges.Parent})
	} else {
		parent = nil
	}

	var mention *User
	if f.Edges.Mention != nil {
		mention = ToUserResponse(&entity.User{User: *f.Edges.Mention})
	} else {
		mention = nil
	}

	return &Feedback{
		ID:        f.ID,
		Content:   f.Content,
		Author:    *ToUserResponse(&entity.User{User: *f.Edges.Author}),
		Mention:   mention,
		Parent:    parent,
		CreatedAt: f.CreatedAt,
		UpdatedAt: f.UpdatedAt,
	}
}
