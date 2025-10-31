package service

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"voice/writer/internal/api/infrastructure/repository"

	"voice/writer/internal/api/domain/model"

	sharedModel "github.com/daeroworld/shared/model"

	"github.com/google/uuid"
)

type Service struct {
	fileRepo  repository.IRepository[sharedModel.File]
	chunkRepo repository.IRepository[sharedModel.Chunk]
}

func NewService(fileRepo repository.IRepository[sharedModel.File], chunkRepo repository.IRepository[sharedModel.Chunk]) *Service {
	return &Service{
		fileRepo:  fileRepo,
		chunkRepo: chunkRepo,
	}
}

func (svc *Service) Generate(id string, audio []byte, slices int) (uuid.UUID, error) {
	savedsharedModel, err := svc.fileRepo.Save(sharedModel.CreateFile(id, len(audio), slices))

	return savedsharedModel.ID, err
}

func (svc *Service) Slice(id string, audio []byte) (int, error) {
	filePath, err := svc.writeTempAudio(id, audio)
	if err != nil {
		return 0, err
	}
	path, err := svc.runWhisper(filePath)
	if err != nil {
		return 0, err
	}
	segments, err := svc.loadWhisperJson(path)
	if err != nil {
		return 0, err
	}
	for index, seg := range segments {
		out, err := svc.sliceAudio(filePath, seg)
		if err != nil {
			fmt.Println("Error slicing", err)
		}
		svc.chunkRepo.Save(entity.CreateChunk(id, out, index))
		fmt.Printf("Created %-15s  (%.2f → %.2f)  %s\n", out, seg.Start, seg.End, seg.Text)

	}
	svc.removeSliceAudioDir(filePath)
	return len(segments), err
}

func (svc *Service) writeTempAudio(id string, audio []byte) (string, error) {
	tempDir, err := os.MkdirTemp("", "audio")
	if err != nil {
		return "", err
	}

	// Generate filename using ID
	filePath := filepath.Join(tempDir, id+".wav")

	// Create file
	f, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Write audio bytes
	if _, err := f.Write(audio); err != nil {
		return "", err
	}

	return filePath, nil
}

func (svc *Service) runWhisper(filename string) (string, error) {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	jsonOut := base + ".json"
	dir := filepath.Dir(filename)
	file := filepath.Base(filename)
	cmd := exec.Command("whisper", file, "--model", "medium", "--output_format", "json", "--language", "Korean")
	cmd.Dir = dir // <-- IMPORTANT

	out, err := cmd.CombinedOutput()
	fmt.Println(string(out))

	return jsonOut, err
}

func (svc *Service) loadWhisperJson(path string) ([]model.WhisperSegment, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var w model.WhisperJson
	err = json.Unmarshal(b, &w)
	return w.Segments, err
}

func (svc *Service) sliceAudio(filePath string, seg model.WhisperSegment) ([]byte, error) {
	dir := filepath.Dir(filePath)
	out := filepath.Join(dir, fmt.Sprintf("chunk_%03d.wav", seg.ID))
	cmd := exec.Command("ffmpeg",
		"-y",
		"-i", filePath,
		"-ss", fmt.Sprintf("%.3f", seg.Start),
		"-to", fmt.Sprintf("%.3f", seg.End),
		"-c", "copy",
		out,
	)
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	// Return file data as []byte
	return os.ReadFile(out)
}

func (svc *Service) removeSliceAudioDir(filePath string) error {
	dir := filepath.Dir(filePath)
	if err := os.RemoveAll(dir); err != nil {
		// we already have the data, so return data + error
		return err
	}
	return nil
}
