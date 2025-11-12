package controller

import (
	"voice/writer/internal/api/domain/service"
)

type Controller struct {
	svc service.IService
}

func NewController(svc service.IService) *Controller {
	return &Controller{
		svc: svc,
	}
}

func (ctrl *Controller) Generate(filename string, audio []byte) (string, error) {
	uuid, err := ctrl.svc.Init(filename, audio)
	if err != nil {
		return "", err
	}
	slices, err := ctrl.svc.Slice(filename, audio)
	if err != nil {
		return "", err
	}
	ctrl.svc.CompleteChunking(uuid, slices)
	return uuid.String(), err
}
