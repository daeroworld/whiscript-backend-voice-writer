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

func (ctrl *Controller) Generate(id string, audio []byte) (string, error) {
	slices, err := ctrl.svc.Slice(id, audio)
	if err != nil {
		return "", err
	}
	uuid, err := ctrl.svc.Generate(id, audio, slices)
	if err != nil {
		return "", err
	}
	return uuid.String(), err
}
