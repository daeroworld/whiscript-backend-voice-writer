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

func (s *AwsService) CreatePresignPostUrl(objectKey string) (*model.PresignResult, error) {
	return s.presigner.PresignPut(objectKey, "audio/wav", 1*time.Minute)
}

func (s *AwsService) Get(objectKey string) ([]byte, error) {
	return s.s3.Get(objectKey)
}

func (s *AwsService) Delete(objectKey string) error {
	return s.s3.Delete(objectKey)
}
