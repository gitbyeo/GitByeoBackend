package presenter

type Farm struct {
	Rices []*Rice `json:"rices"`
}

func NewFarm(rices []*Rice) *Farm {
	return &Farm{
		Rices: rices,
	}
}
