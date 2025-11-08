package presenter

import "github.com/janghanul090801/GitByeo/entity"

type Farm struct {
	ID     entity.ID `json:"id"`
	UserID entity.ID `json:"user_id"`
	Rices  []byte    `json:"rices"`
	Year   int       `json:"year"`
	Month  int8      `json:"month"`
}

func ToFarmResponse(f *entity.Farm) *Farm {
	return &Farm{
		ID:     f.ID,
		UserID: f.Edges.User.ID,
		Rices:  f.Rices,
		Year:   f.Year,
		Month:  f.Month,
	}
}
