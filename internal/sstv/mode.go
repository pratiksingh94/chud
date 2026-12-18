package sstv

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
