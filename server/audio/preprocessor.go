package audio

import (
	"log"
)

// Preprocessor handles audio preprocessing before ASR.
// Ported from the desktop version's internal/audio/preprocessor.go.
type Preprocessor struct {
	enableNormalize bool
	enableVAD       bool
}

// NewPreprocessor creates a new audio preprocessor.
func NewPreprocessor(enableNormalize, enableVAD bool) *Preprocessor {
	return &Preprocessor{
		enableNormalize: enableNormalize,
		enableVAD:       enableVAD,
	}
}

// Process takes raw float32 samples (16kHz mono) and returns preprocessed segments.
// Each segment is an independent speech region suitable for ASR.
func (p *Preprocessor) Process(samples []float32) [][]float32 {
	if len(samples) == 0 {
		return nil
	}

	// Step 1: DC offset removal
	samples = removeDCOffset(samples)

	// Step 2: Peak normalization to ±0.95
	if p.enableNormalize {
		samples = peakNormalize(samples, 0.95)
	}

	// Step 3: VAD segmentation
	if p.enableVAD {
		segments := vadSegment(samples)
		if len(segments) > 0 {
			log.Printf("[preprocessor] VAD found %d speech segment(s)", len(segments))
			return segments
		}
		log.Printf("[preprocessor] VAD found no speech, using full audio")
	}

	return [][]float32{samples}
}

func removeDCOffset(samples []float32) []float32 {
	if len(samples) == 0 {
		return samples
	}
	var sum float64
	for _, s := range samples {
		sum += float64(s)
	}
	mean := float32(sum / float64(len(samples)))
	result := make([]float32, len(samples))
	for i, s := range samples {
		result[i] = s - mean
	}
	return result
}

func peakNormalize(samples []float32, targetPeak float32) []float32 {
	if len(samples) == 0 {
		return samples
	}
	var maxAbs float32
	for _, s := range samples {
		if s < 0 {
			s = -s
		}
		if s > maxAbs {
			maxAbs = s
		}
	}
	if maxAbs < 1e-6 {
		return samples
	}
	scale := targetPeak / maxAbs
	if scale > 10.0 {
		scale = 10.0
	}
	result := make([]float32, len(samples))
	for i, s := range samples {
		result[i] = s * scale
	}
	return result
}

// vadSegment splits audio into speech segments using energy-based VAD.
// Speech segments separated by >1s silence are returned as separate segments.
func vadSegment(samples []float32) [][]float32 {
	const (
		windowSize   = 480   // 30ms at 16kHz
		energyThresh = 0.01  // RMS threshold for speech
		gapSamples   = 16000 // 1 second gap = split point
		minSegment   = 4800  // minimum 300ms segment
	)

	if len(samples) < windowSize {
		return [][]float32{samples}
	}

	type region struct{ start, end int }
	var speechRegions []region
	inSpeech := false
	var currentStart int
	silenceCount := 0

	for i := 0; i+windowSize <= len(samples); i += windowSize {
		var sum float64
		for j := i; j < i+windowSize; j++ {
			s := float64(samples[j])
			sum += s * s
		}
		energy := sum / float64(windowSize)
		isSpeech := energy > energyThresh*energyThresh

		if isSpeech {
			if !inSpeech {
				currentStart = i
				inSpeech = true
			}
			silenceCount = 0
		} else if inSpeech {
			silenceCount += windowSize
			if silenceCount >= gapSamples {
				endPos := i - silenceCount + windowSize
				if endPos-currentStart >= minSegment {
					speechRegions = append(speechRegions, region{currentStart, endPos})
				}
				inSpeech = false
				silenceCount = 0
			}
		}
	}

	if inSpeech {
		endPos := len(samples)
		if endPos-currentStart >= minSegment {
			speechRegions = append(speechRegions, region{currentStart, endPos})
		}
	}

	if len(speechRegions) == 0 {
		return nil
	}

	segments := make([][]float32, len(speechRegions))
	for i, r := range speechRegions {
		seg := make([]float32, r.end-r.start)
		copy(seg, samples[r.start:r.end])
		segments[i] = seg
	}
	return segments
}
