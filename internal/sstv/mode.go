package sstv

import "sort"

type ModeInfo struct {
	Name        string
	VIS         uint8
	Width       int
	Height      int
	ColorSpace  string
	SampleRate  int
	DurationSec int
	SyncMs      float64
	PorchMs     float64
	LineMs      float64
}

type Encoder interface {
	Encode(inputPath, outputPath string) (samples []int16, sampleRate int, err error)
}

type Decoder interface {
	Decode(inputPath, outputPath string, freqs []float64) error
}

type Mode interface {
	Encoder
	Decoder
	Name() string
	VIS() uint8
	Info() ModeInfo
}

var (
	modesByName = make(map[string]Mode)
	modesByVIS  = make(map[uint8]Mode)
)

func Register(m Mode) {
	modesByName[m.Name()] = m
	modesByVIS[m.VIS()] = m
}

func GetMode(name string) (Mode, bool) {
	m, ok := modesByName[name]
	return m, ok
}

func GetModeByVIS(vis uint8) (Mode, bool) {
	m, ok := modesByVIS[vis]
	return m, ok
}

func ListModes() []Mode {
	list := make([]Mode, 0, len(modesByName))
	for _, m := range modesByName {
		list = append(list, m)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].Name() < list[j].Name()
	})

	return list
}

func ModeNames() []string {
	list := ListModes()
	names := make([]string, len(list))

	for i, m := range list {
		names[i] = m.Name()
	}

	return names
}
