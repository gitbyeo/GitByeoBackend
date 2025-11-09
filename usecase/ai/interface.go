package ai

type UseCase interface {
	GetCommitAnalyze(patches string) (string, error)
}
