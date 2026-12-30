package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Every text in the code has all eight other translations, with the same number slots.
func TestTexts(t *testing.T) {
	files, _ := filepath.Glob("*_windows.go")
	call := regexp.MustCompile(`\btr\("(?:[^"\\]|\\.)*", ("(?:[^"\\]|\\.)*")\)`)
	cur := regexp.MustCompile(`\{"[A-Z]{3}", "[^"]*", ("[^"]*")\}`)
	verb := regexp.MustCompile(`%[.\d]*[a-z]`)
	n := 0
	for _, f := range files {
		b, _ := os.ReadFile(f)
		for _, m := range append(call.FindAllStringSubmatch(string(b), -1), cur.FindAllStringSubmatch(string(b), -1)...) {
			en, err := strconv.Unquote(m[1])
			if err != nil {
				t.Fatal(err)
			}
			n++
			all, ok := i18n[en]
			if !ok {
				t.Errorf("%s: no translations for %q", f, en)
				continue
			}
			more, ok := i18nMore[en]
			if !ok {
				t.Errorf("%s: %q is missing in the newer languages", f, en)
			}
			for i, s := range append(all[:], more[:]...) {
				if s == "" || strings.Join(verb.FindAllString(s, -1), " ") != strings.Join(verb.FindAllString(en, -1), " ") {
					t.Errorf("%q #%d: %q", en, i, s)
				}
			}
		}
	}
	if n < 70 {
		t.Fatalf("only %d texts found", n)
	}
	t.Log(n, "texts checked")
}
