package postgresql

import (
	sharedModel "github.com/daeroworld/shared/model"
	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	"github.com/daeroworld/shared/database"
)

type FileRepository struct {
	postgresql *database.PostgresqlWrapper
}

func NewFileRepository(postgresql *database.PostgresqlWrapper) *FileRepository {
	return &FileRepository{
		postgresql: postgresql,
	}
}

func (repo *FileRepository) Create(f *sharedModel.File) (*sharedModel.File, error) {
	if err := repo.postgresql.Driver.Create(f).Error; err != nil {
		return nil, err
	}
	return f, nil
}

func (repo *FileRepository) Upsert(f *sharedModel.File) (*sharedModel.File, error) {
	if err := repo.postgresql.Driver.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		UpdateAll: true,
	}).Create(f).Error; err != nil {
		return nil, err
	}
	return f, nil
}

func (repo *FileRepository) UpdateStatusAndCount(id uuid.UUID, status sharedModel.FileStatus, count int) error {
	return repo.postgresql.Driver.
		Model(&sharedModel.File{}).
		Where("id = ?", id).
		Update("status", int(status)).
		Update("count", count).Error
}

func (repo *FileRepository) UpdateStatus(id uuid.UUID, status sharedModel.FileStatus) error {
	return repo.postgresql.Driver.
		Model(&sharedModel.File{}).
		Where("id = ?", id).
		Update("status", int(status)).Error
}

func (repo *FileRepository) UpdateCount(id uuid.UUID, count int) error {
	return repo.postgresql.Driver.
		Model(&sharedModel.File{}).
		Where("id = ?", id).
		Update("count", count).Error
}
