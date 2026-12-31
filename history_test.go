package main

import (
	"os"
	"testing"
	"time"
)

func TestHistory(t *testing.T) {
	os.Remove(historyFile())
	defer func() { history = nil; os.Remove(historyFile()) }()
	now := time.Now()
	loadHistory(30)
	if len(history) != 0 {
		t.Fatal("not empty")
	}
	old := histEntry{now.AddDate(0, 0, -40).Unix(), "en", "ar", "Old one", "قديم"}
	history = []histEntry{old}
	if err := writeHistory(); err != nil {
		t.Fatal(err)
	}
	a := histEntry{now.Add(-time.Hour).Unix(), "en", "ar", "Break a leg\nat work", "أتمنى لكَ التوفيق"}
	b := histEntry{now.Unix(), "ja", "ar", "おはよう", "صباح الخير"}
	addHistory(a, 30)
	addHistory(a, 30) // the same highlight again
	addHistory(b, 30)
	loadHistory(30)
	if len(history) != 2 || history[0] != a || history[1] != b {
		t.Fatalf("%+v", history)
	}
	for q, want := range map[string]int{"": 2, "  ": 2, "BREAK leg": 1, "اتمني التوفيق": 1, "おは": 1, "الخير": 1, "zzz": 0, "leg الخير": 0} {
		if got := searchHistory(q); len(got) != want {
			t.Errorf("%q: %d", q, len(got))
		}
	}
	if searchHistory("")[0] != b {
		t.Error("newest first")
	}
	f, _ := os.OpenFile(historyFile(), os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`{"at":123,"to":"ar","te`) // the PC went off in the middle of a line
	f.Close()
	loadHistory(30)
	if len(history) != 2 {
		t.Error("a broken line must be skipped", len(history))
	}
	if clearHistory() != nil || len(history) != 0 {
		t.Error("clear")
	}
	if _, err := os.Stat(historyFile()); err == nil {
		t.Error("the file must be gone")
	}
	for i := 0; i < maxHistory+500; i++ {
		history = append(history, histEntry{now.Unix(), "", "ar", "x", "y"})
	}
	if pruneHistory(30, now); len(history) != maxHistory {
		t.Error(len(history))
	}
}

func TestDaysApart(t *testing.T) {
	at := func(s string) time.Time { x, _ := time.ParseInLocation("2006-01-02 15:04", s, time.Local); return x }
	for _, c := range []struct {
		a, b string
		n    int
	}{{"2026-12-30 23:59", "2026-12-31 00:01", 1}, {"2026-12-31 00:01", "2026-12-31 23:59", 0}, {"2026-12-31 10:00", "2027-01-01 09:00", 1}, {"2026-12-01 10:00", "2026-12-31 09:00", 30}} {
		if n := daysApart(at(c.a), at(c.b)); n != c.n {
			t.Error(c, n)
		}
	}
}

// After the broken line, the next translation still starts on a line of its own.
func TestHistoryAfterBreak(t *testing.T) {
	defer func() { history = nil; os.Remove(historyFile()) }()
	os.WriteFile(historyFile(), []byte(`{"at":123,"to":"ar","te`), 0o600)
	loadHistory(30)
	e := histEntry{time.Now().Unix(), "en", "ar", "Hi", "هلا"}
	addHistory(e, 30)
	loadHistory(30)
	if len(history) != 1 || history[0] != e {
		t.Fatal(history)
	}
}

func TestDropHistory(t *testing.T) {
	os.Remove(historyFile())
	defer func() { history = nil; os.Remove(historyFile()) }()
	n := time.Now().Unix()
	a, b, c := histEntry{n - 2, "en", "ar", "a", "1"}, histEntry{n - 1, "en", "ar", "b", "2"}, histEntry{n, "en", "ar", "c", "3"}
	for _, e := range []histEntry{a, b, c} {
		addHistory(e, 30)
	}
	dropHistory(b)
	loadHistory(30)
	if len(history) != 2 || history[0] != a || history[1] != c {
		t.Fatalf("%+v", history)
	}
	dropHistory(b) // not there any more
	dropHistory(a)
	dropHistory(c)
	if _, err := os.Stat(historyFile()); len(history) != 0 || !os.IsNotExist(err) {
		t.Fatal("not empty", history, err)
	}
}
