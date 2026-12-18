package wav

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// not a chud when you write your own wav writer
func WriteWav(w io.Writer, samples []int16, sampleRate int, numChannels int) error {
	bitsPerSample := 16
	byteRate := sampleRate * numChannels * (bitsPerSample / 8)
	blockAlign := numChannels * (bitsPerSample / 8)

	dataSize := len(samples) * 2
	chunkSize := 36 + dataSize

	if _, err := w.Write([]byte("RIFF")); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint32(chunkSize)); err != nil {
		return err
	}

	if _, err := w.Write([]byte("WAVE")); err != nil {
		return err
	}

	if _, err := w.Write([]byte("fmt ")); err != nil {
		return err
	}

	// subchunk 16 bit for pcm
	if err := binary.Write(w, binary.LittleEndian, uint32(16)); err != nil {
		return err
	}

	// audio format 1 for PCM
	if err := binary.Write(w, binary.LittleEndian, uint16(1)); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint16(numChannels)); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint32(sampleRate)); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint32(byteRate)); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint16(blockAlign)); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint16(bitsPerSample)); err != nil {
		return err
	}

	// data subchunk
	if _, err := w.Write([]byte("data")); err != nil {
		return err
	}

	if err := binary.Write(w, binary.LittleEndian, uint32(dataSize)); err != nil {
		return err
	}

	return binary.Write(w, binary.LittleEndian, samples)
}

func WriteWAVFile(outputPath string, samples []int16, sampleRate int) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer f.Close()

	if err := WriteWav(f, samples, sampleRate, 1); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}
