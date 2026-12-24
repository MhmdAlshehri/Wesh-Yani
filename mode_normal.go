//go:build !cputest && !store

package main

// The normal app. mode_cpu.go is the test build, which behaves as on a PC without a graphics card.

const (
	appName    = "WeshYani" // settings folder, registry and window names; people see name() and title()
	enginePort = "127.0.0.1:11811"
	cpuOnly    = false
	storeBuild = false
)
