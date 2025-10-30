package service

import "github.com/google/uuid"

type IService interface {
	Generate(id string, audio []byte) (uuid.UUID, error)
}
