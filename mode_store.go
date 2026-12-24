//go:build store

package main

// The Microsoft Store build. It is the same app, except where the Store works differently:
// the engine ships inside the package instead of being downloaded, the Store does the updates,
// and Windows itself switches "start with Windows" on and off (see store/AppxManifest.xml).

const (
	appName    = "WeshYani"
	enginePort = "127.0.0.1:11811"
	cpuOnly    = false
	storeBuild = true
)
