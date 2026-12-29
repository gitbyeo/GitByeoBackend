package github

import (
	"context"
	"github.com/GitByeo/GitByeoBackend/entity"
)

type UseCase interface {
	LoadFromGithub(ctx context.Context, user *entity.User) error
	SaveCommitDetail(ctx context.Context, userID *entity.ID) error
}
