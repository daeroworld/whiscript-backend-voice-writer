package postgresql

import (
	"voice/writer/internal/api/infrastructure/model"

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

func (repo *ChunkRepository) Save(c *model.Chunk) (*model.Chunk, error) {
	if err := repo.postgresql.Driver.Create(c).Error; err != nil {
		return nil, err
	}
	return c, nil
}
