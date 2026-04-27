package audio

import (
	"encoding/binary"
	"fmt"
	"io"
)

// WAV header constants
const (
	wavHeaderSize = 44
	wavPCMFormat  = 1
)

// WAVInfo contains parsed WAV file metadata.
type WAVInfo struct {
	SampleRate    uint32
	NumChannels   uint16
	BitsPerSample uint16
	DataSize      uint32
	NumSamples    int
	DurationMs    int
}

// DecodeWAV reads a WAV file from the reader and returns float32 samples (normalized to [-1, 1])
// along with WAV metadata. Only supports 16-bit PCM mono/stereo at 16kHz.
func DecodeWAV(r io.Reader) ([]float32, *WAVInfo, error) {
	// Read RIFF header
	var riffID [4]byte
	if err := binary.Read(r, binary.LittleEndian, &riffID); err != nil {
		return nil, nil, fmt.Errorf("failed to read RIFF header: %w", err)
	}
	if string(riffID[:]) != "RIFF" {
		return nil, nil, fmt.Errorf("not a valid WAV file: missing RIFF header")
	}

	var fileSize uint32
	if err := binary.Read(r, binary.LittleEndian, &fileSize); err != nil {
		return nil, nil, fmt.Errorf("failed to read file size: %w", err)
	}

	var waveID [4]byte
	if err := binary.Read(r, binary.LittleEndian, &waveID); err != nil {
		return nil, nil, fmt.Errorf("failed to read WAVE header: %w", err)
	}
	if string(waveID[:]) != "WAVE" {
		return nil, nil, fmt.Errorf("not a valid WAV file: missing WAVE header")
	}

	// Parse chunks
	var info WAVInfo
	var pcmData []byte
	fmtFound := false

	for {
		var chunkID [4]byte
		if err := binary.Read(r, binary.LittleEndian, &chunkID); err != nil {
			if err == io.EOF {
				break
			}
			return nil, nil, fmt.Errorf("failed to read chunk ID: %w", err)
		}

		var chunkSize uint32
		if err := binary.Read(r, binary.LittleEndian, &chunkSize); err != nil {
			return nil, nil, fmt.Errorf("failed to read chunk size: %w", err)
		}

		switch string(chunkID[:]) {
		case "fmt ":
			if err := parseFmtChunk(r, chunkSize, &info); err != nil {
				return nil, nil, err
			}
			fmtFound = true

		case "data":
			info.DataSize = chunkSize
			pcmData = make([]byte, chunkSize)
			if _, err := io.ReadFull(r, pcmData); err != nil {
				return nil, nil, fmt.Errorf("failed to read PCM data: %w", err)
			}

		default:
			// Skip unknown chunks
			skip := make([]byte, chunkSize)
			if _, err := io.ReadFull(r, skip); err != nil {
				return nil, nil, fmt.Errorf("failed to skip chunk %s: %w", string(chunkID[:]), err)
			}
		}
	}

	if !fmtFound {
		return nil, nil, fmt.Errorf("WAV file missing fmt chunk")
	}
	if pcmData == nil {
		return nil, nil, fmt.Errorf("WAV file missing data chunk")
	}

	// Validate format
	if info.BitsPerSample != 16 {
		return nil, nil, fmt.Errorf("unsupported bits per sample: %d (only 16-bit supported)", info.BitsPerSample)
	}
	if info.SampleRate != 16000 {
		return nil, nil, fmt.Errorf("unsupported sample rate: %d (only 16000 Hz supported)", info.SampleRate)
	}

	// Convert PCM16 to float32
	samples := pcm16ToFloat32(pcmData, info.NumChannels)
	info.NumSamples = len(samples)
	info.DurationMs = len(samples) * 1000 / int(info.SampleRate)

	return samples, &info, nil
}

func parseFmtChunk(r io.Reader, size uint32, info *WAVInfo) error {
	var audioFormat uint16
	if err := binary.Read(r, binary.LittleEndian, &audioFormat); err != nil {
		return fmt.Errorf("failed to read audio format: %w", err)
	}
	if audioFormat != wavPCMFormat {
		return fmt.Errorf("unsupported audio format: %d (only PCM supported)", audioFormat)
	}

	if err := binary.Read(r, binary.LittleEndian, &info.NumChannels); err != nil {
		return fmt.Errorf("failed to read num channels: %w", err)
	}
	if err := binary.Read(r, binary.LittleEndian, &info.SampleRate); err != nil {
		return fmt.Errorf("failed to read sample rate: %w", err)
	}

	// Skip byte rate (4 bytes) and block align (2 bytes)
	var byteRate uint32
	var blockAlign uint16
	binary.Read(r, binary.LittleEndian, &byteRate)
	binary.Read(r, binary.LittleEndian, &blockAlign)

	if err := binary.Read(r, binary.LittleEndian, &info.BitsPerSample); err != nil {
		return fmt.Errorf("failed to read bits per sample: %w", err)
	}

	// Skip any extra fmt bytes
	remaining := int(size) - 16
	if remaining > 0 {
		skip := make([]byte, remaining)
		io.ReadFull(r, skip)
	}

	return nil
}

// pcm16ToFloat32 converts 16-bit signed PCM bytes to float32 samples.
// If stereo, it mixes down to mono by averaging channels.
func pcm16ToFloat32(data []byte, numChannels uint16) []float32 {
	numFrames := len(data) / (2 * int(numChannels))
	samples := make([]float32, numFrames)

	if numChannels == 1 {
		for i := 0; i < numFrames; i++ {
			val := int16(binary.LittleEndian.Uint16(data[i*2:]))
			samples[i] = float32(val) / 32768.0
		}
	} else {
		// Mix down to mono
		for i := 0; i < numFrames; i++ {
			var sum float32
			for ch := 0; ch < int(numChannels); ch++ {
				offset := (i*int(numChannels) + ch) * 2
				val := int16(binary.LittleEndian.Uint16(data[offset:]))
				sum += float32(val) / 32768.0
			}
			samples[i] = sum / float32(numChannels)
		}
	}

	return samples
}
