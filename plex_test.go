package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestPlexHas(t *testing.T) {
	for s, want := range map[string]bool{
		"وش يعني؟ ١٢٣ «نعم» 5,000 = 125": true, "یہ کیا ہے؟ ٹھیک ہے ڑ ں ے ۂ": true, "پژگچ می‌خواهم ۱۲۳": true,
		"Where is the café?\r\n": true, "✓ انتسخ": true, "日本語": false, "हिन्दी": false, "한국어": false, "شكرا 😀": false, "": true,
	} {
		if plexHas(s) != want {
			t.Errorf("plexHas(%q) = %v", s, !want)
		}
	}
	if len(plexRanges) < 100 || letterRanges([]byte("no")) != nil {
		t.Error("ranges", len(plexRanges))
	}
	if !hasArabic("a ب") || hasArabic("a 5؟") {
		t.Error("hasArabic")
	}
	// every text of the app in these three languages is drawn in one font
	for en, all := range i18n {
		for _, s := range []string{all[7], i18nMore[en][4]} {
			if !plexHas(s) {
				t.Errorf("%q", s)
			}
		}
	}
	files, _ := filepath.Glob("*_windows.go")
	for _, f := range files {
		b, _ := os.ReadFile(f)
		for _, m := range regexp.MustCompile(`\btr\("((?:[^"\\]|\\.)*)", "`).FindAllStringSubmatch(string(b), -1) {
			if !plexHas(m[1]) {
				t.Errorf("%s: %q", f, m[1])
			}
		}
	}
}
