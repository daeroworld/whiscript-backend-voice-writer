package service

import "github.com/google/uuid"

type IService interface {
	Generate(id string, audio []byte, slices int) (uuid.UUID, error)
	Slice(id string, audio []byte) (int, error)
}
