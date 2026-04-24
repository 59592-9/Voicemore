//go:build !darwin && !windows

package main

import _ "embed"

//go:embed build/app_icon.png
var unixIconPNG []byte

var appIcon = unixIconPNG
var trayIconWin = unixIconPNG
var trayIconMac = unixIconPNG
