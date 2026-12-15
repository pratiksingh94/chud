package wav

// i hate this.

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type WAV struct {
	AudioFormat   uint16
	Channels      uint16
	SampleRate    uint32
	ByteRate      uint32
	BlockAlign    uint16
	BitsPerSample uint16
	Data          []byte
}

func ReadWAV(path string) (*WAV, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAV: %w", err)
	}
	defer file.Close()

	// RIFF header
	var riff [4]byte
	if _, err := io.ReadFull(file, riff[:]); err != nil {
		return nil, err
	}

	if string(riff[:]) != "RIFF" {
		return nil, fmt.Errorf("invalid RIFF header")
	}

	var fileSize uint32
	if err := binary.Read(file, binary.LittleEndian, &fileSize); err != nil {
		return nil, err
	}

	if fileSize < 4 {
		return nil, fmt.Errorf("invalid RIFF size")
	}

	var wave [4]byte
	if _, err := io.ReadFull(file, wave[:]); err != nil {
		return nil, err
	}

	if string(wave[:]) != "WAVE" {
		return nil, fmt.Errorf("invalid WAVE identifier")
	}

	w := &WAV{}
	var hasFmt, hasData bool

	// chunks
	for {
		var chunkID [4]byte
		if _, err := io.ReadFull(file, chunkID[:]); err != nil {
			if err == io.EOF && hasFmt && hasData {
				break
			}
			return nil, fmt.Errorf("failed reading chunk ID: %w", err)
		}

		var chunkSize uint32
		if err := binary.Read(file, binary.LittleEndian, &chunkSize); err != nil {
			return nil, err
		}

		switch string(chunkID[:]) {
		case "fmt ":
			if chunkSize < 16 {
				return nil, fmt.Errorf("invalid fmt chunk size")
			}

			if err := binary.Read(file, binary.LittleEndian, &w.AudioFormat); err != nil {
				return nil, err
			}
			if err := binary.Read(file, binary.LittleEndian, &w.Channels); err != nil {
				return nil, err
			}
			if err := binary.Read(file, binary.LittleEndian, &w.SampleRate); err != nil {
				return nil, err
			}
			if err := binary.Read(file, binary.LittleEndian, &w.ByteRate); err != nil {
				return nil, err
			}
			if err := binary.Read(file, binary.LittleEndian, &w.BlockAlign); err != nil {
				return nil, err
			}
			if err := binary.Read(file, binary.LittleEndian, &w.BitsPerSample); err != nil {
				return nil, err
			}

			if _, err := io.CopyN(io.Discard, file, int64(chunkSize-16)); err != nil {
				return nil, err
			}

			hasFmt = true

		case "data":
			if !hasFmt {
				return nil, fmt.Errorf("data chunk encountered before fmt chunk")
			}

			w.Data = make([]byte, chunkSize)
			if _, err := io.ReadFull(file, w.Data); err != nil {
				return nil, err
			}

			hasData = true

		default:
			if _, err := io.CopyN(io.Discard, file, int64(chunkSize)); err != nil {
				return nil, err
			}
		}

		// RIFF chunks are word-aligned
		if chunkSize%2 != 0 {
			if _, err := io.CopyN(io.Discard, file, 1); err != nil {
				return nil, err
			}
		}

		if hasFmt && hasData {
			break
		}
	}

	if !hasFmt || !hasData {
		return nil, fmt.Errorf("missing fmt or data chunk")
	}

	// validate PCM format
	if w.AudioFormat != 1 {
		return nil, fmt.Errorf("unsupported audio format: %d", w.AudioFormat)
	}

	if w.Channels == 0 || w.SampleRate == 0 {
		return nil, fmt.Errorf("invalid audio metadata")
	}

	if w.BitsPerSample != 8 &&
		w.BitsPerSample != 16 &&
		w.BitsPerSample != 24 &&
		w.BitsPerSample != 32 {
		return nil, fmt.Errorf("unsupported bit depth: %d", w.BitsPerSample)
	}

	expectedAlign := w.Channels * (w.BitsPerSample / 8)
	if w.BlockAlign != expectedAlign {
		return nil, fmt.Errorf("invalid block alignment")
	}

	if uint64(len(w.Data))%uint64(w.BlockAlign) != 0 {
		return nil, fmt.Errorf("incomplete audio frame")
	}

	return w, nil
}

func (w *WAV) GetSamples() ([]float64, error) {
	if w.AudioFormat != 1 {
		return nil, fmt.Errorf("only integer PCM is supported")
	}

	bytesPerSample := int(w.BitsPerSample / 8)

	if bytesPerSample != 1 && bytesPerSample != 2 && bytesPerSample != 3 && bytesPerSample != 4 {
		return nil, fmt.Errorf("unsupported bit depth: %d", w.BitsPerSample)
	}

	if w.Channels == 0 {
		return nil, fmt.Errorf("invalid channel count")
	}

	if w.BlockAlign != uint16(bytesPerSample)*w.Channels {
		return nil, fmt.Errorf("invalid block alignment")
	}

	if len(w.Data)%int(w.BlockAlign) != 0 {
		return nil, fmt.Errorf("incomplete audio frame")
	}

	numFrames := len(w.Data) / int(w.BlockAlign)
	samples := make([]float64, numFrames)

	for fr := 0; fr < numFrames; fr++ {
		var mixed float64

		for ch := 0; ch < int(w.Channels); ch++ {
			offset := fr*int(w.BlockAlign) + ch*bytesPerSample
			var sample float64

			switch w.BitsPerSample {
			case 8:
				sample = (float64(w.Data[offset]) - 128) / 128.0
			case 16:
				raw := int16(binary.LittleEndian.Uint16(w.Data[offset:]))
				sample = float64(raw) / 32768.0
			case 24:
				raw := int32(w.Data[offset]) | int32(w.Data[offset+1])<<8 | int32(w.Data[offset+2])<<16

				if raw&0x800000 != 0 {
					raw |= ^int32(0xFFFFFF)
				}

				sample = float64(raw) / 8388608.0
			case 32:
				raw := int32(binary.LittleEndian.Uint32(w.Data[offset:]))
				sample = float64(raw) / 2147483648.0
			}

			mixed += sample
		}

		samples[fr] = mixed / float64(w.Channels)
		//// fmt.Println(samples[fr])
		//  fmt.Println(samples)
	}

	return samples, nil
}
