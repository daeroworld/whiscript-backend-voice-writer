package s3

import (
	"context"
	"time"
	"voice/writer/internal/api/infrastructure/model"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Presigner struct {
	bucket string
	client *s3.PresignClient
}

func NewPresigner(cfg aws.Config, bucket string) *Presigner {
	return &Presigner{
		bucket: bucket,
		client: s3.NewPresignClient(
			s3.NewFromConfig(cfg),
		),
	}
}

func (p *Presigner) PresignPut(
	objectKey string,
	contentType string,
	expire time.Duration,
) (*model.PresignResult, error) {
	ctx := context.Background()

	req, err := p.client.PresignPutObject(
		ctx,
		&s3.PutObjectInput{
			Bucket:      aws.String(p.bucket),
			Key:         aws.String(objectKey),
			ContentType: aws.String(contentType),
		},
		s3.WithPresignExpires(expire),
	)
	if err != nil {
		return nil, err
	}

	return &model.PresignResult{
		UploadUrl: req.URL,
		ObjectKey: objectKey,
	}, nil
}
