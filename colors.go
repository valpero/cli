package main

import "os"

// ANSI colors — disabled automatically when output is not a TTY.
var (
	colorReset  string
	colorGreen  string
	colorRed    string
	colorYellow string
	colorCyan   string
	colorBold   string
	colorMuted  string
)

func init() {
	if isTTY() {
		colorReset  = "\033[0m"
		colorGreen  = "\033[32m"
		colorRed    = "\033[31m"
		colorYellow = "\033[33m"
		colorCyan   = "\033[36m"
		colorBold   = "\033[1m"
		colorMuted  = "\033[2m"
	}
}

func isTTY() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
