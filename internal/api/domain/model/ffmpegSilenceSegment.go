package model

type FfmpegSegment struct {
	Index     int
	Start     float64
	End       float64
	IsSilence bool
}

type FfmpegJson struct {
	Segments []FfmpegSegment `json:"segments"`
}
