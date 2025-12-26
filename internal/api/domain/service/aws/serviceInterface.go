package aws

import "voice/writer/internal/api/infrastructure/model"

type IService interface {
	CreatePresignPostUrl() (*model.PresignResult, error)
}
