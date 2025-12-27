package aws

import "voice/writer/internal/api/infrastructure/model"

type IService interface {
	CreatePresignPostUrl(objectKey string) (*model.PresignResult, error)
	Get(objectKey string) ([]byte, error)
	Delete(objectKey string) error
}
