package postgresql

import (
	sharedModel "github.com/daeroworld/shared/model"
	"github.com/google/uuid"
)

type IFileRepository interface {
	Create(f *sharedModel.File) (*sharedModel.File, error)
	Upsert(f *sharedModel.File) (*sharedModel.File, error)
	UpdateStatusAndCount(id uuid.UUID, status sharedModel.FileStatus, count int) error
	UpdateStatus(id uuid.UUID, status sharedModel.FileStatus) error
	UpdateCount(id uuid.UUID, count int) error
}
