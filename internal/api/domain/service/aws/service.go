package aws

import (
	"time"
	"voice/writer/internal/api/infrastructure/model"
	"voice/writer/internal/api/infrastructure/s3"
)

type AwsService struct {
	presigner *s3.Presigner
	s3        *s3.S3
}

func NewAwsService(presigner *s3.Presigner, s3 *s3.S3) *AwsService {
	return &AwsService{
		presigner: presigner,
		s3:        s3,
	}
}

func (s *AwsService) CreatePresignPostUrl(objectkey string) (*model.PresignResult, error) {
	return s.presigner.PresignPut(objectkey, "audio/wav", 1*time.Minute)
}
