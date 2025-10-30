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

	_, err := h.ctrl.Generate(req.GetJobId(), req.GetAudio())
	if err != nil {

		return &pb.VoiceSubmitResponse{}, err
	}

	return &pb.VoiceSubmitResponse{}, err
}
