package postgresql

import (
	sharedModel "github.com/daeroworld/shared/model"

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

func (repo *FileRepository) Save(f *sharedModel.File) (*sharedModel.File, error) {
	if err := repo.postgresql.Driver.Create(f).Error; err != nil {
		return nil, err
	}
	return f, nil
}
