package main

import (
	"strings"
	"unicode"
)

type Lang struct{ Code, Model, EnName, Native string }

// Model is the code TranslateGemma expects.
var langs = []Lang{
	{"ar", "ar", "Arabic", "العربية"},
	{"en", "en", "English", "English"},
	{"fr", "fr", "French", "Français"},
	{"es", "es", "Spanish", "Español"},
	{"ru", "ru", "Russian", "Русский"},
	{"ja", "ja", "Japanese", "日本語"},
	{"tr", "tr", "Turkish", "Türkçe"},
	{"zh", "zh-Hans", "Chinese", "中文"},
	{"hi", "hi", "Hindi", "हिन्दी"},
	{"ur", "ur", "Urdu", "اردو"},
}

func langOf(code string) Lang {
	for _, l := range langs {
		if l.Code == code {
			return l
		}
	}
	return langs[0]
}

func needsBig(code string) bool { return code == "hi" || code == "ur" }
func isRTL(code string) bool    { return code == "ar" || code == "ur" }

var stop = map[string]string{
	"en": "the of and to in is are was you your for with that this it on have be not from by at or an we they he she his her will can what how when all new more get",
	"fr": "le la les des du de et est une un pour dans que qui pas vous nous je il elle ce cette sur avec sont au aux plus ne votre bonjour merci mais ou être",
	"es": "el la los las de del y es una un para en que no con por se su al lo como más está son usted hola gracias pero muy este esta tu si",
	"tr": "ve bir bu için ile da de ne çok mi mı var yok ben sen biz siz olarak daha gibi kadar ama değil merhaba teşekkürler her olan iyi nasıl",
}
var stopSets = func() map[string]map[string]bool {
	m := map[string]map[string]bool{}
	for l, s := range stop {
		m[l] = map[string]bool{}
		for _, w := range strings.Fields(s) {
			m[l][w] = true
		}
	}
	return m
}()

// detect returns the language code, or "" when the text has no letters.
func detect(s string) string {
	n := map[string]int{}
	urdu := 0
	for _, r := range s {
		switch {
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			n["ja"] += 3
		case unicode.Is(unicode.Han, r):
			n["zh"]++
		case unicode.Is(unicode.Arabic, r) && unicode.IsLetter(r):
			n["ar"]++
			if strings.ContainsRune("ٹڈڑےںھہگچپکیۓ", r) {
				urdu++
			}
		case unicode.Is(unicode.Cyrillic, r):
			n["ru"]++
		case unicode.Is(unicode.Devanagari, r):
			n["hi"]++
		case unicode.Is(unicode.Latin, r):
			n["latin"]++
		}
	}
	best, top := "", 0
	for _, k := range []string{"ja", "zh", "ar", "ru", "hi", "latin"} {
		c := n[k]
		if k == "latin" { // one CJK or Arabic character carries more than one Latin letter
			c /= 3
			if c == 0 && n[k] > 0 {
				c = 1
			}
		}
		if c > top {
			best, top = k, c
		}
	}
	switch best {
	case "zh":
		if n["ja"] > 0 {
			return "ja"
		}
	case "ar":
		if urdu*8 >= n["ar"] {
			return "ur"
		}
	case "latin":
		return detectLatin(s)
	}
	return best
}

func detectLatin(s string) string {
	low := strings.ToLower(strings.ReplaceAll(s, "İ", "i"))
	score := map[string]int{}
	for _, w := range strings.FieldsFunc(low, func(r rune) bool { return !unicode.IsLetter(r) }) {
		for l, set := range stopSets {
			if set[w] {
				score[l] += 2
			}
		}
	}
	for _, r := range low {
		switch r {
		case 'ğ', 'ş', 'ı':
			score["tr"] += 3
		case 'ñ', '¿', '¡', 'á', 'í', 'ó', 'ú':
			score["es"] += 3
		case 'è', 'ê', 'à', 'ù', 'œ', 'û', 'î', 'ô', 'ë':
			score["fr"] += 3
		case 'é':
			score["fr"] += 2
			score["es"]++
		case 'ç':
			score["fr"]++
			score["tr"]++
		case 'ö', 'ü':
			score["tr"]++
		}
	}
	best, top := "en", score["en"]
	for _, l := range []string{"fr", "es", "tr"} {
		if score[l] > top {
			best, top = l, score[l]
		}
	}
	return best
}

// worthTranslating filters out links, file paths and bare symbols.
func worthTranslating(s string) bool {
	letters := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters == 0 {
		return false
	}
	if !strings.ContainsAny(s, " \n\t") {
		l := strings.ToLower(s)
		if strings.Contains(l, "://") || strings.HasPrefix(l, "www.") || strings.Contains(l, `:\`) || strings.Contains(l, "@") {
			return false
		}
		if letters == 1 && detect(s) == "en" {
			return false
		}
	}
	return true
}
