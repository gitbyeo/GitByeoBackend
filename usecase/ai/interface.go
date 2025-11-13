package ai

import "context"

type UseCase interface {
	GetCommitAnalyze(ctx context.Context, patches string) (string, error)
}
