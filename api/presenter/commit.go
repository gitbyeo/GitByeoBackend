package presenter

import (
	"github.com/janghanul090801/GitByeo/entity"
	"time"
)

type Commit struct {
	ID              entity.ID `json:"id"`
	RepositoryName  string    `json:"repository_name"`
	CommitMessage   string    `json:"commit_message"`
	BranchName      string    `json:"branch_name"`
	GithubCreatedAt time.Time `json:"github_created_at"`
	Additions       int       `json:"additions"`
	Deletions       int       `json:"deletions"`
	IsPublic        bool      `json:"is_public"`
}

func ToCommitResponse(a *entity.Analysis) *Commit {
	return &Commit{
		ID:              a.ID,
		RepositoryName:  a.RepositoryName,
		CommitMessage:   a.CommitMessage,
		BranchName:      a.BranchName,
		GithubCreatedAt: a.GithubCreatedAt,
		Additions:       a.Additions,
		Deletions:       a.Deletions,
		IsPublic:        a.IsPublic,
	}
}
