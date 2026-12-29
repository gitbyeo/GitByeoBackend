package presenter

import "github.com/GitByeo/GitByeoBackend/entity"

type CommitAnalysis struct {
	Commit
	Context string       `json:"context"`
	Files   []CommitFile `json:"files"`
}

func ToCommitAnalysis(a *entity.Analysis, files []CommitFile) *CommitAnalysis {
	return &CommitAnalysis{
		Commit:  *ToCommitResponse(a),
		Files:   files,
		Context: a.Context,
	}
}
