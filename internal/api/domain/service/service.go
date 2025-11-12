package service

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"voice/writer/internal/api/domain/model"
	"voice/writer/internal/api/infrastructure/repository"
	"voice/writer/internal/api/infrastructure/repository/postgresql"

	sharedModel "github.com/daeroworld/shared/model"

	"github.com/google/uuid"
)

type Service struct {
	fileRepo  *postgresql.FileRepository
	chunkRepo repository.IRepository[sharedModel.Chunk]
}

func NewService(fileRepo *postgresql.FileRepository, chunkRepo repository.IRepository[sharedModel.Chunk]) *Service {
	return &Service{
		fileRepo:  fileRepo,
		chunkRepo: chunkRepo,
	}
}

func (svc *Service) Generate(filename string, audio []byte) (uuid.UUID, error) {
	savedsharedModel, err := svc.fileRepo.Upsert(sharedModel.CreateFile(filename, len(audio), 0))

	return savedsharedModel.ID, err
}

func (svc *Service) Slice(filename string, audio []byte) (int, error) {
	filePath, err := svc.writeTempAudio(filename, audio)
	if err != nil {
		return 0, err
	}
	// path, err := svc.runWhisper(filePath)
	// if err != nil {
	// 	return 0, err
	// }
	// segments, err := svc.loadWhisperJson(path)
	// if err != nil {
	// 	return 0, err
	// }

	log, err := svc.detectSilence(filePath)
	if err != nil {
		return 0, err
	}
	duration, err := svc.getAudioDuration(filePath)
	if err != nil {
		return 0, err
	}
	segments, err := svc.parseSegments(log, duration)
	if err != nil {
		return 0, err
	}
	skipped := 0
	for index, seg := range segments {
		if seg.IsSilence {
			Float64ToBytes := func(f float64) []byte {
				bits := math.Float64bits(f)
				bytes := make([]byte, 8)
				binary.LittleEndian.PutUint64(bytes, bits)
				return bytes
			}
			svc.chunkRepo.Upsert(sharedModel.CreateChunk(filename, Float64ToBytes(seg.End-seg.Start), index-skipped))
			continue
		}
		out, err := svc.sliceAudioBasedOnFfmpeg(filePath, seg)
		if err != nil {
			fmt.Println("Error slicing", err)
			skipped++
			continue
		}
		svc.chunkRepo.Upsert(sharedModel.CreateChunk(filename, out, index-skipped))
	}
	svc.removeSliceAudioDir(filePath)
	return len(segments) - skipped, err
}

func (svc *Service) getAudioDuration(filePath string) (float64, error) {
	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-of", "csv=p=0",
		"-show_entries", "format=duration",
		filePath,
	)

	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return 0, err
	}

	// Trim output and convert to float seconds
	secondsStr := strings.TrimSpace(out.String())
	seconds, err := strconv.ParseFloat(secondsStr, 64)
	if err != nil {
		return 0, err
	}

	// Convert seconds → milliseconds
	return seconds, nil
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

func (svc *Service) detectSilence(filename string) (string, error) {
	cmd := exec.Command("ffmpeg",
		"-i", filename,
		"-af", "silencedetect=noise=-30dB:d=0.3",
		"-f", "null", "-",
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}

	return string(out), nil
}

func (svc *Service) parseSegments(log string, total float64) ([]model.FfmpegSegment, error) {
	reStart := regexp.MustCompile(`silence_start: ([0-9.]+)`)
	reEnd := regexp.MustCompile(`silence_end: ([0-9.]+)`)

	starts := reStart.FindAllStringSubmatch(log, -1)
	ends := reEnd.FindAllStringSubmatch(log, -1)

	var segments []model.FfmpegSegment
	prevEnd := 0.0
	idx := 0
	for i := range ends {
		start, _ := strconv.ParseFloat(starts[i][1], 64)
		end, _ := strconv.ParseFloat(ends[i][1], 64)
		if start > prevEnd {
			segments = append(segments, model.FfmpegSegment{
				Index:     idx,
				Start:     prevEnd,
				End:       start,
				IsSilence: false,
			})
			idx++
		}
		segments = append(segments, model.FfmpegSegment{
			Index:     idx,
			Start:     start,
			End:       end,
			IsSilence: true,
		})
		idx++
		prevEnd = end
	}
	if prevEnd < total {
		segments = append(segments, model.FfmpegSegment{
			Index:     idx,
			Start:     prevEnd,
			End:       total,
			IsSilence: false,
		})
	}
	return segments, nil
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

func (svc *Service) sliceAudioBasedOnFfmpeg(filePath string, seg model.FfmpegSegment) ([]byte, error) {
	dir := filepath.Dir(filePath)
	out := filepath.Join(dir, fmt.Sprintf("chunk_%03d.wav", seg.Index))

	cmd := exec.Command("ffmpeg",
		"-y",
		"-i", filePath,
		"-ss", fmt.Sprintf("%.3f", seg.Start),
		"-to", fmt.Sprintf("%.3f", seg.End),
		"-c", "copy",
		out,
	)

	stderr, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("[FFMPEG ERROR] %s\n", string(stderr))
		return nil, err
	}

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

func (svc *Service) CompleteChunking(id uuid.UUID, count int) error {
	svc.fileRepo.UpdateCount(id, count)
	svc.fileRepo.UpdateStatus(id, sharedModel.COMPLETED)
	return nil
}
