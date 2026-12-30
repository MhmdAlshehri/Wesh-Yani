package main

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
	"unicode"
)

// Which language a few Latin letters come from, by how often its letter groups occur in each language.
// letters.txt is made from the profiles of langdetect (see LICENSES.txt).

//go:embed letters.txt
var lettersFile string

var latinLangs = []string{"en", "fr", "es", "de", "pt", "tr", "id"}

const rareGroup = 13 // the cost of a group that a language's list does not have

var letterCosts = sync.OnceValue(func() map[string][7]float64 {
	m := map[string][7]float64{}
	for _, line := range strings.Split(lettersFile, "\n") {
		f := strings.Fields(line)
		if len(f) != 8 || f[0] == "#" {
			continue
		}
		var c [7]float64
		for i := range c {
			c[i] = rareGroup
			if n, err := strconv.Atoi(f[i+1]); err == nil {
				c[i] = min(float64(n)/10, rareGroup)
			}
		}
		m[strings.ReplaceAll(f[0], "_", " ")] = c
	}
	return m
})

// letterScore is higher for the languages whose letter groups fit the text. low is in lower case.
func letterScore(low string) (score [7]float64) {
	costs := letterCosts()
	for _, w := range strings.FieldsFunc(low, func(r rune) bool { return !unicode.IsLetter(r) }) {
		rs := []rune(" " + w + " ")
		for i := range rs {
			for n := 1; n <= 3 && i+n <= len(rs); n++ {
				c, ok := costs[string(rs[i:i+n])]
				if !ok {
					continue // in no list: says nothing
				}
				for l := range score {
					score[l] -= c[l]
				}
			}
		}
	}
	return
}
