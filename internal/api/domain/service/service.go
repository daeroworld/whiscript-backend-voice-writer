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

func (svc *Service) Generate(id string, audio []byte) (uuid.UUID, error) {
	entity, err := svc.fileRepo.Save(model.CreateFile(id, audio))
	return entity.ID, err
}
