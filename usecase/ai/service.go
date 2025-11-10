package ai

type Service struct {
}

func (s *Service) GetCommitAnalyze(patches string) (string, error) {
	result := "Test AI Result"
	return result, nil
}

func NewService() *Service {
	return &Service{}
}
