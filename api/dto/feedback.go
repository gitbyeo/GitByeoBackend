package dto

import "github.com/GitByeo/GitByeoBackend/entity"

type CreateFeedbackRequest struct {
	Content string     `json:"content"`
	Mention *entity.ID `json:"mention"`
}
