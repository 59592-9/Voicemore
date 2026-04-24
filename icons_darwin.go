//go:build darwin

package main

import _ "embed"

//go:embed build/app_icon.png
var macAppIconPNG []byte

//go:embed build/darwin/tray_icon.png
var macTrayTemplatePNG []byte

var appIcon = macAppIconPNG
var trayIconMac = macTrayTemplatePNG
var trayIconWin = macAppIconPNG
