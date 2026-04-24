package appdir

import (
	"os"
	"path/filepath"
)

// DataDir is the directory for config, models, logs, and history — next to a loose
// binary, or the enclosing folder when running from macOS *.app/Contents/MacOS
// (e.g. dev: .../bin/Voicemore.app → .../bin). For shipped apps in /Applications,
// uses Contents/Resources when there is no sibling bin/models layout.
func DataDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	exeDir := filepath.Clean(filepath.Dir(exe))
	if filepath.Base(exeDir) != "MacOS" {
		return exeDir
	}
	contents := filepath.Clean(filepath.Join(exeDir, ".."))
	if filepath.Base(contents) != "Contents" {
		return exeDir
	}
	bundle := filepath.Clean(filepath.Join(contents, ".."))
	if filepath.Ext(bundle) != ".app" {
		return exeDir
	}
	hostDir := filepath.Clean(filepath.Join(bundle, ".."))
	if _, err := os.Stat(filepath.Join(hostDir, "models")); err == nil {
		return hostDir
	}
	if filepath.Base(hostDir) == "bin" {
		return hostDir
	}
	// Installed app (e.g. /Applications or DMG): use ~/Library/Application Support/Voicemore
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(contents, "Resources")
	}
	appSupport := filepath.Join(home, "Library", "Application Support", "Voicemore")
	os.MkdirAll(appSupport, 0755)
	return appSupport
}
