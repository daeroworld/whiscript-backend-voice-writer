package controller

import (
	"voice/writer/internal/api/application/model"

	api "github.com/daeroworld/shared/api"
)

type IController interface {
	api.IController
	Generate(id string, audio []byte) (string, error)
	GenerateFromS3(objectKey string) (string, error)
	GetPesign(objectKey string) (*model.Presign, error)
}
