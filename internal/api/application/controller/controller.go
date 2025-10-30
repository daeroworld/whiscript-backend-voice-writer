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
	uuid, err := ctrl.svc.Generate(id, audio)
	return uuid.String(), err
}
