package presenter

type ErrorResponse struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

type SuccessResponse struct {
	Status string `json:"status"`
	Data   string `json:"data"`
}
