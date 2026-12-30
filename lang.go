package main

import (
	"math"
	"regexp"
	"slices"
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
	{"ko", "ko", "Korean", "한국어"},
	{"de", "de", "German", "Deutsch"},
	{"pt", "pt", "Portuguese", "Português"},
	{"id", "id", "Indonesian", "Bahasa Indonesia"},
	{"fa", "fa", "Persian", "فارسی"},
}

// others are read but not offered as a target.
var others = []Lang{
	{"th", "th", "Thai", "ไทย"},
	{"el", "el", "Greek", "Ελληνικά"},
	{"he", "he", "Hebrew", "עברית"},
	{"bn", "bn", "Bengali", "বাংলা"},
}

func langOf(code string) Lang {
	for _, l := range langs {
		if l.Code == code {
			return l
		}
	}
	for _, l := range others {
		if l.Code == code {
			return l
		}
	}
	return langs[0]
}

func needsBig(code string) bool { return code == "hi" || code == "ur" }
func isRTL(code string) bool    { return code == "ar" || code == "ur" || code == "fa" }

var stop = map[string]string{
	"en": "the of and to in is are was you your for with that this it on have be not from by at or an we they he she his her will can what how when all new more get",
	"fr": "va ça le la les des du de et est une un pour dans que qui pas vous nous je il elle ce cette sur avec sont au aux plus ne votre bonjour merci mais ou être",
	"es": "el la los las de del y es una un para en que no con por se su al lo como más está son usted hola gracias pero muy este esta tu si",
	"tr": "ve bir bu için ile da de ne çok mi mı var yok ben sen biz siz olarak daha gibi kadar ama değil merhaba teşekkürler her olan iyi nasıl gün günaydın dün zaman nerede yarın bugün şimdi evet hayır lütfen",
	"de": "der die das und ist nicht ich du er sie wir ihr ein eine einen einem einer mit für auf von zu den dem des im als auch aber oder wie wo wer sind haben hat kann wird bitte danke hallo guten gute tag morgen abend ja nein sehr schön heute mehr nur noch nach bei aus über um wenn dass ihnen",
	"pt": "ser será foi à às até pelo pela quer qualquer certeza você vocês o os um uma não que é de do da dos das em na nos nas com para por seu sua ao mais como está são você obrigado obrigada olá bom boa dia eu ele ela isso esta este muito mas também já quando onde aqui meu minha",
	"id": "yang dan ini itu untuk dengan tidak ada dari ke akan pada adalah saya kamu anda kami kita mereka apa bagaimana selamat pagi siang malam terima kasih bisa sudah belum juga atau karena lebih sangat sekali tapi oleh dalam seperti aku mau makan rumah",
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
	urdu, persian := 0, 0
	for _, r := range s {
		switch {
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			n["ja"] += 3
		case unicode.Is(unicode.Han, r):
			n["zh"]++
		case unicode.Is(unicode.Arabic, r) && unicode.IsLetter(r):
			n["ar"]++
			if strings.ContainsRune("ٹڈڑےںھہۓ", r) {
				urdu++
			} else if strings.ContainsRune("گچپکیژ", r) { // shared by Urdu and Persian, not Arabic
				persian++
			}
		case unicode.Is(unicode.Cyrillic, r):
			n["ru"]++
		case unicode.Is(unicode.Devanagari, r):
			n["hi"]++
		case unicode.Is(unicode.Hangul, r):
			n["ko"]++
		case unicode.Is(unicode.Thai, r):
			n["th"]++
		case unicode.Is(unicode.Greek, r):
			n["el"]++
		case unicode.Is(unicode.Hebrew, r):
			n["he"]++
		case unicode.Is(unicode.Bengali, r):
			n["bn"]++
		case unicode.Is(unicode.Latin, r):
			n["latin"]++
		}
	}
	best, top := "", 0
	for _, k := range []string{"ja", "zh", "ar", "ru", "hi", "ko", "th", "el", "he", "bn", "latin"} {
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
		// kana, or characters written this way only in Japan
		if n["ja"] > 0 || strings.ContainsAny(s, "円気楽広駅図変応続発験検権読売訳戻帰転軽込払働畑峠") {
			return "ja"
		}
	case "ar":
		if urdu > 0 && (urdu+persian)*8 >= n["ar"] {
			return "ur"
		}
		// Persian has its own kaf and yeh, so one of them without the Arabic ones is enough
		if persian*8 >= n["ar"] || persian > 0 && !strings.ContainsAny(s, "كيىةأإ") || persianWord.MatchString(s) {
			return "fa"
		}
	case "latin":
		return detectLatin(s)
	}
	return best
}

// words that Persian uses and Arabic does not
var persianWord = regexp.MustCompile(`(^|[^\p{L}])(است|این|برای|شما|هستم|هستی|هستید|نیست|چطور|می)([^\p{L}]|$)`)

func detectLatin(s string) string {
	best, _, _ := guessLatin(s)
	return best
}

// guessLatin gives the likeliest language, the runner-up, and how far ahead the first one is.
func guessLatin(s string) (string, string, float64) {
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
		case 'ñ', '¿', '¡':
			score["es"] += 3
		case 'á', 'í', 'ó', 'ú':
			score["es"] += 3
			score["pt"] += 2
		case 'ã', 'õ':
			score["pt"] += 4
		case 'ß', 'ä':
			score["de"] += 3
		case 'è', 'ê', 'à', 'ù', 'œ', 'û', 'î', 'ô', 'ë', 'â':
			score["fr"] += 3
			if strings.ContainsRune("êàôâ", r) {
				score["pt"] += 2
			}
		case 'é':
			score["fr"] += 2
			score["es"]++
			score["pt"]++
		case 'ç':
			score["pt"]++
			score["fr"]++
			score["tr"]++
		case 'ö', 'ü':
			score["de"]++
			score["tr"]++
		}
	}
	// groups overlap, so each letter is counted about three times
	letters := letterScore(low)
	best, top, second, next := "en", math.Inf(-1), "", math.Inf(-1)
	for i, l := range latinLangs {
		v := letters[i]/3 + 2.5*float64(score[l])
		if l == "en" {
			v += 3
		}
		if v > top {
			second, next = best, top
			best, top = l, v
		} else if v > next {
			second, next = l, v
		}
	}
	return best, second, top - next
}

// sourceFor is the language to translate from. A few Latin letters can fit two languages: when the first guess
// is the user's own language but it is a close call, the other one is used, so the text is not left untranslated.
func sourceFor(s, target string) string {
	src := detect(s)
	if src == target && slices.Contains(latinLangs, src) {
		if _, second, lead := guessLatin(s); lead < 4 {
			return second
		}
	}
	return src
}

var siteOrFile = regexp.MustCompile(`^[\w-]+(\.[\w-]+)*\.[A-Za-z][\w-]+([/?:#]\S*)?$`)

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
		if strings.Contains(l, "://") || strings.HasPrefix(l, "www.") || strings.Contains(l, `:\`) || strings.Contains(l, "@") || siteOrFile.MatchString(s) {
			return false
		}
		if letters == 1 && detect(s) == "en" {
			return false
		}
	}
	return true
}
