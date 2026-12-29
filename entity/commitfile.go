package entity

import (
	"github.com/GitByeo/GitByeoBackend/ent"
)

type CommitFile struct {
	ent.CommitFile
}

func NewCommitFile(filename string, status string, addition int, deletion int, patch string) *CommitFile {
	return &CommitFile{
		CommitFile: ent.CommitFile{
			Filename: filename,
			Status:   status,
			Addition: addition,
			Deletion: deletion,
			Patch:    patch,
		},
	}
}
