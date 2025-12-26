package aws

import (
	"time"
	"voice/writer/internal/api/infrastructure/model"
	"voice/writer/internal/api/infrastructure/s3"
)

type AwsService struct {
	presigner *s3.Presigner
}

func NewAwsService(presigner *s3.Presigner) *AwsService {
	return &AwsService{
		presigner: presigner,
	}
}

func (s *AwsService) CreatePresignPostUrl(objectkey string) (*model.PresignResult, error) {
	return s.presigner.PresignPut(objectkey, "audio/wav", 1*time.Minute)
}
