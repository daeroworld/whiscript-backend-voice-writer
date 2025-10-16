package service

import (
	"voice/writer/internal/api/infrastructure/repository"
	"voice/writer/internal/model"

	"github.com/google/uuid"
)

type Service struct {
	fileRepo repository.IRepository
}

func NewService(fileRepo repository.IRepository) *Service {
	return &Service{
		fileRepo: fileRepo,
	}
}

func (svc *Service) Generate() (uuid.UUID, error) {
	entity, err := svc.fileRepo.Save(model.NewMockFile())
	return entity.ID, err
}
