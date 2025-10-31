package handler

import (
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
					Id:     jobID,
					Status: "failed",
					Error:  genErr.Error(),
				})
			}

			return stream.SendAndClose(&pb.VoiceSubmitResponse{
				Id:     jobID,
				Status: "success",
				Error:  "",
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
