package postgresql

import (
	sharedModel "github.com/daeroworld/shared/model"

	"github.com/daeroworld/shared/database"
)

type ChunkRepository struct {
	postgresql *database.PostgresqlWrapper
}

func NewChunkRepository(postgresql *database.PostgresqlWrapper) *ChunkRepository {
	return &ChunkRepository{
		postgresql: postgresql,
	}
}

func (repo *ChunkRepository) Save(c *sharedModel.Chunk) (*sharedModel.Chunk, error) {
	if err := repo.postgresql.Driver.Create(c).Error; err != nil {
		return nil, err
	}
	return c, nil
}
