package handler

import (
	"context"
	"io"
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

func (h *GRPCHandler) Submit(stream pb.VoiceWriter_SubmitServer) error {
	var (
		jobID      string
		audioBytes []byte
	)
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			// All chunks received — process the full audio
			_, genErr := h.ctrl.Generate(jobID, audioBytes)
			if genErr != nil {
				return stream.SendAndClose(&pb.VoiceSubmitResponse{
					Id: jobID,
				})
			}

			return stream.SendAndClose(&pb.VoiceSubmitResponse{
				Id: jobID,
			})
		}
		if err != nil {
			return err
		}

		// Initialize job ID once
		if jobID == "" {
			jobID = req.GetJobId()
		}
		audioBytes = append(audioBytes, req.GetAudio()...)
	}
}

func (h *GRPCHandler) Presign(ctx context.Context, req *pb.PresignRequest) (*pb.PresignResponse, error) {
	presign, err := h.ctrl.GetPesign()
	return &pb.PresignResponse{
		Url:       presign.Url,
		ObjectKey: presign.ObjectKey,
	}, err
}
