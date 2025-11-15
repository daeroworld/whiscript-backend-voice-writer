package service

import (
	sharedModel "github.com/daeroworld/shared/model"
)

type IService interface {
	Init(filename string, audio []byte) (*sharedModel.File, error)
	Slice(filename string, audio []byte) (int, error)
	CompleteChunking(file *sharedModel.File, count int) error
}
