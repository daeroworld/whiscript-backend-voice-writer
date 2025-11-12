package service

import (
	"github.com/google/uuid"
)

type IService interface {
	Init(filename string, audio []byte) (uuid.UUID, error)
	Slice(filename string, audio []byte) (int, error)
	CompleteChunking(id uuid.UUID, count int) error
}
