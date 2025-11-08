package github

import (
	"context"
	"github.com/janghanul090801/GitByeo/entity"
)

type UseCase interface {
	LoadFromGithub(ctx context.Context, user *entity.User) error
	SaveCommitDetail(ctx context.Context, userID *entity.ID) ([]*entity.Analysis, error)
}
