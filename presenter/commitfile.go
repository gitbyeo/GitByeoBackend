package presenter

import (
	"github.com/google/uuid"
)

type CommitFile struct {
	ID       uuid.UUID `json:"id"`
	Filename string    `json:"filename"`
	Status   string    `json:"status"`
	Addition int       `json:"addition"`
	Deletion int       `json:"deletion"`
	Patch    string    `json:"patch"`
}

func NewCommitFile(id uuid.UUID, filename string, status string, addition int, deletion int, patch string) *CommitFile {
	return &CommitFile{
		ID:       id,
		Filename: filename,
		Status:   status,
		Addition: addition,
		Deletion: deletion,
		Patch:    patch,
	}
}
