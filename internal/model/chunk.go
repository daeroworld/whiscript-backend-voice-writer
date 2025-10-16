package model

import (
	"time"

	"github.com/google/uuid"
)

type Chunk struct {
	FileID     uuid.UUID
	ID         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ChunkIndex int
	ChunkData  []byte
	CreatedAt  time.Time
}
