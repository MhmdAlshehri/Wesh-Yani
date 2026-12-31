package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// The history of translations. It is off until the user turns it on, and lives in one file on this PC.
// Everything here runs on the window thread.

type histEntry struct {
	At   int64  `json:"at"` // Unix seconds
	From string `json:"from,omitempty"`
	To   string `json:"to"`
	Text string `json:"text"`
	Out  string `json:"out"`
}

const maxHistory = 5000

var (
	history     []histEntry // oldest first
	historyDays = []int{30, 90, 365}
)

func historyFile() string { return filepath.Join(dataDir(), "history.jsonl") }

func loadHistory(days int) {
	history = nil
	b, err := os.ReadFile(historyFile())
	if err != nil {
		return
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 4<<20)
	broken := false
	for sc.Scan() {
		var e histEntry
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.At > 0 && e.Out != "" {
			history = append(history, e)
		} else {
			broken = true // a line cut short by a power loss
		}
	}
	if !pruneHistory(days, time.Now()) && broken { // or the next line would be glued to the broken one
		writeHistory()
	}
}

// pruneHistory drops what is older than days, and reports whether it dropped anything.
func pruneHistory(days int, now time.Time) bool {
	oldest := now.AddDate(0, 0, -days).Unix()
	kept := make([]histEntry, 0, len(history))
	for _, e := range history {
		if e.At >= oldest {
			kept = append(kept, e)
		}
	}
	if len(kept) > maxHistory {
		kept = kept[len(kept)-maxHistory:]
	}
	if len(kept) == len(history) {
		return false
	}
	history = kept
	writeHistory()
	return true
}

func writeHistory() error {
	if len(history) == 0 {
		err := os.Remove(historyFile())
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var b bytes.Buffer
	for _, e := range history {
		line, _ := json.Marshal(e)
		b.Write(line)
		b.WriteByte('\n')
	}
	tmp := historyFile() + ".tmp"
	if err := os.WriteFile(tmp, b.Bytes(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, historyFile())
}

func addHistory(e histEntry, days int) {
	if n := len(history); n > 0 && history[n-1].Text == e.Text && history[n-1].Out == e.Out { // the same highlight again
		return
	}
	history = append(history, e)
	if len(history) > maxHistory+200 || history[0].At < time.Now().AddDate(0, 0, -days).Unix() {
		if pruneHistory(days, time.Now()) {
			return // written with the rest
		}
	}
	f, err := os.OpenFile(historyFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	line, _ := json.Marshal(e)
	f.Write(append(line, '\n'))
}

// dropHistory removes one entry.
func dropHistory(e histEntry) error {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i] == e {
			history = append(history[:i:i], history[i+1:]...)
			return writeHistory()
		}
	}
	return nil
}

func clearHistory() error {
	history = nil
	return writeHistory()
}

// foldText makes searching forgiving: letter case, Arabic marks and the forms of alef, yeh and kaf do not matter.
func foldText(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == 'ـ' || unicode.Is(unicode.Arabic, r) && unicode.Is(unicode.Mn, r):
			return -1
		case strings.ContainsRune("أإآٱ", r):
			return 'ا'
		case r == 'ى' || r == 'ی':
			return 'ي'
		case r == 'ک':
			return 'ك'
		case r == 'ة':
			return 'ه'
		case r == '\n' || r == '\r' || r == '\t':
			return ' '
		}
		return unicode.ToLower(r)
	}, s)
}

// searchHistory gives the entries that hold every word of q, newest first.
func searchHistory(q string) (out []histEntry) {
	words := strings.Fields(foldText(q))
next:
	for i := len(history) - 1; i >= 0; i-- {
		if len(words) > 0 {
			t := foldText(history[i].Text + "\n" + history[i].Out)
			for _, w := range words {
				if !strings.Contains(t, w) {
					continue next
				}
			}
		}
		out = append(out, history[i])
	}
	return
}

// daysApart counts calendar days, so a translation from last night is "yesterday" this morning.
func daysApart(a, b time.Time) int {
	day := func(t time.Time) time.Time {
		y, m, d := t.Date()
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}
	return int(day(b).Sub(day(a)).Hours() / 24)
}
