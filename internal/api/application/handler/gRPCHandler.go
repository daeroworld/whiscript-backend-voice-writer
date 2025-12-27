package handler

import (
	"context"
	"voice/writer/internal/api/application/controller"

	pb "github.com/daeroworld/shared/proto/voice"
)

type GRPCHandler struct {
	pb.UnimplementedVoiceWriterServer
	ctrl controller.IController
}

func NewGRPCHandler(ctrl controller.IController) *GRPCHandler {
	return &GRPCHandler{ctrl: ctrl}
}

func (h *GRPCHandler) Submit(ctx context.Context, req *pb.VoiceSubmitRequest) (*pb.VoiceSubmitResponse, error) {
	objectKey, err := h.ctrl.GenerateFromS3(req.GetObjectKey())
	return &pb.VoiceSubmitResponse{
		Id: objectKey,
	}, err
}

func (h *GRPCHandler) Presign(ctx context.Context, req *pb.PresignRequest) (*pb.PresignResponse, error) {
	presign, err := h.ctrl.GetPesign(req.GetObjectKey())
	return &pb.PresignResponse{
		Url:       presign.Url,
		ObjectKey: presign.ObjectKey,
	}, err
}
