package presenter

import (
	"github.com/google/uuid"
	"time"
)

type SubCommunity struct {
	ID              uuid.UUID `json:"id"`
	Subject         string    `json:"subject"`
	SubjectRealName string    `json:"subject_real_name"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func NewSubCommunity(id uuid.UUID, subject string, subjectRealName string, createdAt time.Time, updatedAt time.Time) *SubCommunity {
	return &SubCommunity{
		ID:              id,
		Subject:         subject,
		SubjectRealName: subjectRealName,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}
}
