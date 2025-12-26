package controller

import (
	"voice/writer/internal/api/domain/service"
	awsService "voice/writer/internal/api/domain/service/aws"
)

type Controller struct {
	svc    service.IService
	awsSvc awsService.IService
}

func NewController(svc service.IService, awsSvc awsService.IService) *Controller {
	return &Controller{
		svc:    svc,
		awsSvc: awsSvc,
	}
}

func (ctrl *Controller) Generate(filename string, audio []byte) (string, error) {
	file, err := ctrl.svc.Init(filename, audio)
	if err != nil {
		return "", err
	}
	slices, err := ctrl.svc.Slice(filename, audio)
	if err != nil {
		return "", err
	}
	ctrl.svc.CompleteChunking(file, slices)
	return file.Id.String(), err
}

func (ctrl *Controller) GetPesign(objectKey string) (string, error) {
	res, err := ctrl.awsSvc.CreatePresignPostUrl(objectKey)
	return res.UploadUrl, err
}
