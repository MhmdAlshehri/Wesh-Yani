//go:build !diag

package main

const diag = false

func note(string, ...any) {}
func pointerInfo() string { return "" }
func pointerShown() bool  { return false }
