package main

import (
	"embed"
	"io/fs"
)

//go:embed frontend/dist
var embeddedAssets embed.FS

var assets, _ = fs.Sub(embeddedAssets, "frontend/dist")
