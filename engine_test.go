package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadEngine(t *testing.T) {
	d := os.Getenv("ENGINE_OUT")
	if d == "" {
		t.Skip()
	}
	var a, b int64
	if err := downloadEngine(context.Background(), d, func(x, y int64) { a, b = x, y }); err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatal(a, b)
	}
	if _, err := os.Stat(filepath.Join(d, "ollama.exe")); err != nil {
		t.Fatal(err)
	}
}
