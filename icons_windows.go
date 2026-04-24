//go:build windows

package main

import _ "embed"

//go:embed build/windows/icon.ico
var winIconICO []byte

var appIcon = winIconICO
var trayIconWin = winIconICO
var trayIconMac = winIconICO
