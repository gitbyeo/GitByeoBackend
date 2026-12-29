package presenter

import (
	"github.com/GitByeo/GitByeoBackend/entity"
	"github.com/google/uuid"
)

type CommitFile struct {
	ID       uuid.UUID `json:"id,omitempty"`
	Filename string    `json:"filename,omitempty"`
	Status   string    `json:"status,omitempty"`
	Addition int       `json:"addition,omitempty"`
	Deletion int       `json:"deletion,omitempty"`
	Patch    string    `json:"patch,omitempty"`
}

func ToCommitFile(f *entity.CommitFile) *CommitFile {
	return &CommitFile{
		ID:       f.ID,
		Filename: f.Filename,
		Status:   f.Status,
		Addition: f.Addition,
		Deletion: f.Deletion,
		Patch:    f.Patch,
	}
}
