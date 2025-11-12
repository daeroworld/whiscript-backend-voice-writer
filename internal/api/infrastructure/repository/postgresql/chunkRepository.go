package postgresql

import (
	sharedModel "github.com/daeroworld/shared/model"
	"gorm.io/gorm/clause"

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

func (repo *ChunkRepository) Upsert(c *sharedModel.Chunk) (*sharedModel.Chunk, error) {
	if err := repo.postgresql.Driver.
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			UpdateAll: true,
		}).
		Create(c).Error; err != nil {
		return nil, err
	}
	return c, nil
}
