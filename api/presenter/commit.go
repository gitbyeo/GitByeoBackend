package presenter

//
//import (
//	"github.com/janghanul090801/GitByeo/entity"
//	"time"
//)
//
//type Commit struct {
//	ID              entity.ID `json:"id"`
//	RepositoryName  string    `json:"repository_name"`
//	CommitMessage   string    `json:"commit_message"`
//	BranchName      string    `json:"branch_name"`
//	GithubCreatedAt time.Time `json:"github_created_at"`
//	Additions       int       `json:"additions"`
//	Deletions       int       `json:"deletions"`
//}
//
//func ToCommitResponse(e *entity.Event) *Commit {
//	return &Commit{
//		ID:              e.ID,
//		RepositoryName: e.Edges.Repo.Name,
//		CommitMessage: e.
//	}
//}
