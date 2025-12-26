package controller

import (
	api "github.com/daeroworld/shared/api"
)

type IController interface {
	api.IController
	Generate(id string, audio []byte) (string, error)
	GetPesign(objectKey string) (string, error)
}
