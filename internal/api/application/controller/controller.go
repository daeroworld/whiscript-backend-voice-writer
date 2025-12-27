package controller

import (
	"voice/writer/internal/api/application/model"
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

func (ctrl *Controller) GenerateFromS3(objectKey string) (string, error) {
	audio, err := ctrl.awsSvc.Get(objectKey)
	if err != nil {
		return "", err
	}
	file, err := ctrl.svc.Init(objectKey, audio)
	if err != nil {
		return "", err
	}
	slices, err := ctrl.svc.Slice(objectKey, audio)
	if err != nil {
		return "", err
	}
	ctrl.svc.CompleteChunking(file, slices)
	ctrl.awsSvc.Delete(objectKey)
	return file.Id.String(), err
}

func (ctrl *Controller) GetPesign(objectKey string) (*model.Presign, error) {
	res, err := ctrl.awsSvc.CreatePresignPostUrl(objectKey)
	return &model.Presign{
		Url:       res.UploadUrl,
		ObjectKey: res.ObjectKey,
	}, err
}
