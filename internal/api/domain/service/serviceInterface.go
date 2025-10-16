package service

import "github.com/google/uuid"

type IService interface {
	Generate() (uuid.UUID, error)
}
