package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
	"time"
)

type Analysis struct {
	ent.Analysis
}

func NewAnalysis(context string, commitMessage, RepositoryName, BranchName string, additions int, deletions int, GithubCreatedAt time.Time) *Analysis {
	return &Analysis{
		Analysis: ent.Analysis{
			Context:         context,
			CommitMessage:   commitMessage,
			RepositoryName:  RepositoryName,
			BranchName:      BranchName,
			Additions:       additions,
			Deletions:       deletions,
			GithubCreatedAt: GithubCreatedAt,
		},
	}
}
