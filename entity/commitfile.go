package entity

import (
	"github.com/janghanul090801/GitByeo/ent"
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
