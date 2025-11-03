package dto

import "github.com/janghanul090801/GitByeo/entity"

type CreateFeedbackRequest struct {
	Content string     `json:"content"`
	Mention *entity.ID `json:"mention"`
}
