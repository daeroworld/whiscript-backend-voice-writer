package aws

import "voice/writer/internal/api/infrastructure/model"

type IService interface {
	CreatePresignPostUrl(objectkey string) (*model.PresignResult, error)
}
