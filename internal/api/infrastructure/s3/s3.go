package s3

import (
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3 struct {
	Client *s3.Client
	Bucket string
}

func NewS3(cfg aws.Config, bucket string) *S3 {

	client := s3.NewFromConfig(cfg)

	return &S3{
		Client: client,
		Bucket: bucket,
	}
}

func (s *S3) Get(

	objectKey string,
) ([]byte, error) {
	ctx := context.Background()
	out, err := s.Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return nil, err
	}
	defer out.Body.Close()

	return io.ReadAll(out.Body)
}

func (s *S3) Delete(objectKey string) error {
	ctx := context.Background()

	_, err := s.Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(objectKey),
	})

	return err
}
