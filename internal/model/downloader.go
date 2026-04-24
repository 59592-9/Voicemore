package model

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"voicemore/internal/logger"
)

// ProgressCallback is called with download progress (percent, downloaded bytes, total bytes).
type ProgressCallback func(percent float64, downloaded, total int64)

// modelFiles lists the files to download and their approximate sizes for progress calculation.
var modelFiles = []struct {
	Name string
	Size int64 // approximate size in bytes for progress weighting
}{
	{"model.int8.onnx", 239233841},
	{"tokens.txt", 315894},
}

// Download downloads model files from a HuggingFace-compatible base URL.
// baseURL should be like "https://hf-mirror.com/csukuangfj/.../resolve/main"
// Files downloaded: model.int8.onnx, tokens.txt → saved into modelsDir/sensevoice/
func Download(primaryURL, fallbackURL, modelsDir string, progress ProgressCallback) error {
	sensevoiceDir := filepath.Join(modelsDir, "sensevoice")
	if err := os.MkdirAll(sensevoiceDir, 0755); err != nil {
		return fmt.Errorf("failed to create models dir: %w", err)
	}

	var totalSize int64
	for _, f := range modelFiles {
		totalSize += f.Size
	}

	var downloadedSoFar int64

	for _, f := range modelFiles {
		destPath := filepath.Join(sensevoiceDir, f.Name)

		// Skip if file already exists with correct size
		if info, err := os.Stat(destPath); err == nil && info.Size() > 0 {
			logger.Info("File %s already exists (%d bytes), skipping", f.Name, info.Size())
			downloadedSoFar += info.Size()
			if progress != nil {
				pct := float64(downloadedSoFar) / float64(totalSize) * 100
				progress(pct, downloadedSoFar, totalSize)
			}
			continue
		}

		primaryFileURL := primaryURL + "/" + f.Name
		fallbackFileURL := fallbackURL + "/" + f.Name

		logger.Info("Downloading %s from primary: %s", f.Name, primaryFileURL)
		err := downloadFile(primaryFileURL, destPath, func(pct float64, downloaded, total int64) {
			if progress != nil {
				overallDownloaded := downloadedSoFar + downloaded
				overallPct := float64(overallDownloaded) / float64(totalSize) * 100
				progress(overallPct, overallDownloaded, totalSize)
			}
		})
		if err != nil {
			logger.Info("Primary URL failed for %s: %v, trying fallback", f.Name, err)
			err = downloadFile(fallbackFileURL, destPath, func(pct float64, downloaded, total int64) {
				if progress != nil {
					overallDownloaded := downloadedSoFar + downloaded
					overallPct := float64(overallDownloaded) / float64(totalSize) * 100
					progress(overallPct, overallDownloaded, totalSize)
				}
			})
			if err != nil {
				return fmt.Errorf("download failed for %s from both URLs: %w", f.Name, err)
			}
		}

		downloadedSoFar += f.Size
	}

	logger.Info("Model download complete")
	return nil
}

func downloadFile(url, destPath string, progress ProgressCallback) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	totalBytes := resp.ContentLength
	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()

	buf := make([]byte, 32*1024)
	var downloaded int64
	lastPercent := -1.0

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := out.Write(buf[:n]); writeErr != nil {
				return writeErr
			}
			downloaded += int64(n)

			if totalBytes > 0 && progress != nil {
				pct := float64(downloaded) / float64(totalBytes) * 100
				if pct-lastPercent >= 0.5 {
					lastPercent = pct
					progress(pct, downloaded, totalBytes)
				}
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			return readErr
		}
	}

	return nil
}
