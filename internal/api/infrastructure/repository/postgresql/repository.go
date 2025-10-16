package postgresql

import (
	"voice/writer/internal/model"

	"github.com/daeroworld/shared/database"
)

type FileRepository struct {
	postgresql *database.PostgresqlWrapper
}

func NewRepository(postgresql *database.PostgresqlWrapper) *FileRepository {
	return &FileRepository{
		postgresql: postgresql,
	}
}

func (repo *FileRepository) Save(f *model.File) (*model.File, error) {
	if err := repo.postgresql.Driver.Create(f).Error; err != nil {
		return nil, err
	}
	return f, nil
}
