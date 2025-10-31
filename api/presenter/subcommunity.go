package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"

	"github.com/google/uuid"
)

type SubCommunity struct {
	ID              uuid.UUID `json:"id"`
	Subject         string    `json:"subject"`
	SubjectRealName string    `json:"subject_real_name"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func ToSubCommunityResponse(sc *entity.SubCommunity) *SubCommunity {
	if sc == nil {
		return nil
	}
	return &SubCommunity{
		ID:              sc.ID,
		Subject:         sc.Subject,
		SubjectRealName: sc.SubjectRealName,
		CreatedAt:       sc.CreatedAt,
		UpdatedAt:       sc.UpdatedAt,
	}
}
