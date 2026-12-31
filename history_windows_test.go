package main

import (
	"os"
	"testing"
)

func TestOldSettings(t *testing.T) { // settings saved by 1.1 have none of the new values
	was := cfg
	defer func() { saveConfig(was) }()
	os.WriteFile(dataDir()+"/settings.json", []byte(`{"target":"hi","currency":"SAR","quality":"small","auto":true,"font_size":15,"back":3023131,"text":16777215,"agreed":1,"seen":"1.1"}`), 0o644)
	c, first := loadConfig()
	if first || c.Look != "auto" || c.History || c.HistoryDays != 30 || c.Target != "hi" || c.Quality != "small" || c.FontSize != 15 {
		t.Fatalf("%+v", c)
	}
	if !newsDue(c, first) {
		t.Error("the page for 1.2 must show")
	}
}
