//go:build cputest

package main

// The test build: translates on the processor only and says how long it took, to show how the app feels
// on an office laptop. It shares the downloaded engine and models with the normal app, and nothing else.

const (
	appName    = "WeshYaniCPUTest"
	enginePort = "127.0.0.1:11812" // not the normal app's engine, which may be using the graphics card
	cpuOnly    = true
	storeBuild = false
)
