package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type File struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Filename       string
	DurationMs     int64
	Format         string
	SizeBytes      int64
	TotalChunks    int
	ChunksReceived int `gorm:"default:0"`
	WaveformData   []byte
	Status         string                 `gorm:"default:pending"`
	WhisperConfig  map[string]interface{} `gorm:"type:jsonb"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func CreateFile(id string, audio []byte) *File {
	return &File{
		ID:           uuid.New(),
		Filename:     id,
		DurationMs:   12500, // 2minutes 5 seconds
		Format:       "wav",
		SizeBytes:    int64(len(audio)),
		TotalChunks:  20,
		WaveformData: audio,
		Status:       "completed",
		CreatedAt:    time.Now().Add(-5 * time.Minute),
		UpdatedAt:    time.Now(),
	}
}

func NewMockFile() *File {
	waveform := []float32{0.1, 0.5, -0.3, 0.7, -0.2}
	waveformBytes, _ := json.Marshal(waveform)
	return &File{
		ID:           uuid.New(),
		Filename:     "sample_audio.mp3",
		DurationMs:   12500, // 2minutes 5 seconds
		Format:       "mp3",
		SizeBytes:    5242880,
		TotalChunks:  20,
		WaveformData: waveformBytes,
		Status:       "completed",
		CreatedAt:    time.Now().Add(-5 * time.Minute),
		UpdatedAt:    time.Now(),
	}
}
