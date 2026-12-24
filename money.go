package main

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Amount is one sum of money found in a text.
type Amount struct {
	Value     float64
	Code      string
	Ambiguous bool // a bare ¥ can be yen or yuan
	start     int
	end       int
}

type curTok struct {
	text   []rune
	code   string
	symbol bool // $, €, 円: needs no word boundary
	exact  bool // ISO code: upper case only, so "try 5" is not Turkish lira
	after  bool // only valid after the number ("5000 won", not "won 5 games")
}

var curTokens = buildTokens()

func buildTokens() []curTok {
	var out []curTok
	add := func(code, list string, symbol, exact, after bool) {
		for _, t := range strings.Split(list, "|") {
			out = append(out, curTok{[]rune(t), code, symbol, exact, after})
		}
	}
	for _, c := range strings.Fields("USD EUR GBP JPY CNY SAR AED KWD QAR BHD OMR EGP JOD TRY RUB INR PKR KRW CAD AUD NZD CHF SEK NOK DKK HKD SGD TWD THB MYR IDR PHP VND BRL MXN PLN CZK HUF ILS ZAR UAH KZT MAD TND DZD LBP IQD YER") {
		add(c, c, false, true, false)
	}
	sym := func(code, list string) { add(code, list, true, false, false) }
	word := func(code, list string) { add(code, list, false, false, false) }
	aft := func(code, list string) { add(code, list, false, false, true) }

	sym("USD", "us$|$|＄|美元|美金|ドル|米ドル|달러")
	word("USD", "us dollars|us dollar|dollars|dollar|bucks|دولارات|دولارا|دولاراً|دولار|دولار أمريكي|dólares|dólar|dolares|dolar|долларов|доллара|доллар|डॉलर|ڈالر")
	sym("CAD", "ca$|c$|加元|カナダドル")
	word("CAD", "canadian dollars|canadian dollar|دولار كندي")
	sym("AUD", "au$|a$|澳元|豪ドル")
	word("AUD", "australian dollars|australian dollar|دولار أسترالي|دولار استرالي")
	sym("HKD", "hk$|港元|港币|香港ドル")
	sym("SGD", "sg$|s$")
	sym("TWD", "nt$")
	sym("NZD", "nz$")
	sym("BRL", "r$")
	word("BRL", "reais")
	sym("EUR", "€|欧元|ユーロ")
	word("EUR", "euros|euro|يورو|евро|यूरो|یورو")
	sym("GBP", "£|￡|英镑|ポンド")
	word("GBP", "pounds sterling|british pounds|pounds|pound|quid|جنيه إسترليني|جنيه استرليني|livres sterling|libras esterlinas|фунтов")
	sym("JPY", "jp¥|円|日元|日圓")
	word("JPY", "japanese yen|yens|yen|ين ياباني|ين|иен|иены|येन")
	sym("CNY", "cn¥|人民币|人民元|元|块")
	word("CNY", "rmb|chinese yuan|yuans|yuan|يوان صيني|يوان|юаней|юаня|юань|युआन|یوآن")
	sym("¥", "¥|￥")
	sym("KRW", "₩|원|韩元|ウォン")
	aft("KRW", "korean won|won|وون|вон")
	sym("SAR", "﷼|⃁|リヤル")
	word("SAR", "saudi riyals|saudi riyal|riyals|riyal|ريال سعودي|ريالات|ريال|ر.س|риалов|سعودی ریال|ریال")
	word("QAR", "qatari riyals|ريال قطري|ر.ق")
	word("OMR", "omani rials|ريال عماني")
	word("YER", "ريال يمني")
	word("AED", "dirhams|dirham|درهم إماراتي|درهم اماراتي|دراهم|درهم|د.إ|дирхамов")
	word("MAD", "درهم مغربي")
	word("KWD", "kuwaiti dinars|kuwaiti dinar|دينار كويتي|د.ك")
	word("BHD", "bahraini dinars|دينار بحريني")
	word("JOD", "jordanian dinars|دينار أردني|دينار اردني")
	word("IQD", "دينار عراقي")
	word("EGP", "egyptian pounds|egyptian pound|جنيه مصري|جنيهات|جنيه|ج.م")
	sym("TRY", "₺|土耳其里拉|トルコリラ")
	word("TRY", "turkish liras|turkish lira|liras|lira|ليرة تركية|ليره تركيه|türk lirası|лир")
	add("TRY", "TL", false, true, false)
	sym("RUB", "₽|卢布|ルーブル")
	word("RUB", "rubles|ruble|roubles|rouble|روبل|рублей|рубля|рубль|руб|р.|rublos|roubles")
	sym("INR", "₹|印度卢比")
	word("INR", "indian rupees|rupees|rupee|روبية هندية|روبية|रुपये|रुपए|रुपया|рупий")
	word("PKR", "pakistani rupees|روبية باكستانية|روپے|روپیہ|روپئے")
	sym("CHF", "瑞士法郎")
	word("CHF", "swiss francs|swiss franc|فرنك سويسري")
	sym("UAH", "₴")
	sym("ILS", "₪")
	sym("VND", "₫")
	sym("THB", "฿")
	word("THB", "baht")
	sym("PHP", "₱")

	for i := range out {
		if !out[i].exact {
			out[i].text = []rune(strings.ToLower(string(out[i].text)))
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].text) > len(out[j].text) })
	return out
}

type multTok struct {
	text []rune
	by   float64
}

var multTokens = buildMults()

func buildMults() []multTok {
	var out []multTok
	add := func(by float64, list string) {
		for _, t := range strings.Split(list, "|") {
			out = append(out, multTok{[]rune(t), by})
		}
	}
	add(1e3, "k|thousand|ألف|الف|آلاف|الاف|mille|mil|тысяч|тысячи|тыс.|тыс|bin|千|हज़ार|हजार|ہزار")
	add(1e4, "万|萬")
	add(1e5, "lakh|lakhs|लाख|لاکھ")
	add(1e6, "m|mn|million|millions|مليون|ملايين|millones|millón|миллионов|миллиона|миллион|млн|milyon|百万")
	add(1e7, "crore|crores|करोड़|کروڑ")
	add(1e8, "亿|億")
	add(1e9, "b|bn|billion|billions|مليار|مليارات|milliards|milliard|миллиардов|млрд|milyar")
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].text) > len(out[j].text) })
	return out
}

var numRe = regexp.MustCompile(`\d{1,3}(?:[ \x{00A0}\x{202F}]\d{3})+(?:[.,]\d{1,2})?|\d[\d.,']*`)

// normalize maps Arabic, Urdu, Hindi and full-width digits to ASCII, one rune to one rune.
func normalize(s string) []rune {
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case r >= '٠' && r <= '٩':
			rs[i] = r - '٠' + '0'
		case r >= '۰' && r <= '۹':
			rs[i] = r - '۰' + '0'
		case r >= '०' && r <= '९':
			rs[i] = r - '०' + '0'
		case r >= '０' && r <= '９':
			rs[i] = r - '０' + '0'
		case r == '٬' || r == '，':
			rs[i] = ','
		case r == '٫':
			rs[i] = '.'
		}
	}
	return rs
}

func parseNumber(s string) (float64, bool) {
	s = strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "", "'", "").Replace(s)
	s = strings.TrimRight(s, ".,")
	dot, com := strings.LastIndex(s, "."), strings.LastIndex(s, ",")
	switch {
	case dot >= 0 && com >= 0: // the later one is the decimal mark
		if dot > com {
			s = strings.ReplaceAll(s, ",", "")
		} else {
			s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
		}
	case dot >= 0 || com >= 0:
		sep, at := ".", dot
		if com >= 0 {
			sep, at = ",", com
		}
		thousands := strings.Count(s, sep) > 1 || (len(s)-at-1 == 3 && at <= 3 && s[0] != '0')
		if thousands {
			s = strings.ReplaceAll(s, sep, "")
		} else {
			s = strings.Replace(s, sep, ".", 1)
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil && v > 0
}

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) }
func isSpace(r rune) bool {
	return r == ' ' || r == '\u00a0' || r == '\u202f' || r == '\t'
}

func hasAt(rs, tok []rune, at int) bool {
	if at < 0 || at+len(tok) > len(rs) {
		return false
	}
	for i, r := range tok {
		if rs[at+i] != r {
			return false
		}
	}
	return true
}

func isCJK(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul)
}

func findMoney(text string) []Amount {
	orig := normalize(text)
	low := make([]rune, len(orig))
	for i, r := range orig {
		low[i] = unicode.ToLower(r)
	}
	pick := func(t curTok) []rune {
		if t.exact {
			return orig
		}
		return low
	}
	str := string(orig)
	var out []Amount
	for _, loc := range numRe.FindAllStringIndex(str, -1) {
		num := strings.TrimRight(str[loc[0]:loc[1]], ".,'")
		val, ok := parseNumber(num)
		if !ok {
			continue
		}
		start := len([]rune(str[:loc[0]]))
		end := start + len([]rune(num))
		// multiplier straight after the number
		p := end
		for p < len(low) && isSpace(low[p]) {
			p++
		}
		for _, m := range multTokens {
			if !hasAt(low, m.text, p) {
				continue
			}
			e := p + len(m.text)
			if e < len(low) && isWord(low[e]) && !isCJK(m.text[0]) {
				continue
			}
			val *= m.by
			end = e
			break
		}

		// currency to the right
		p = end
		for p < len(low) && isSpace(low[p]) {
			p++
		}
		for _, f := range []string{"de ", "d'", "d’", "of "} {
			if hasAt(low, []rune(f), p) {
				p += len([]rune(f))
				break
			}
		}
		var right, left *curTok
		rEnd, lStart := 0, 0
		for i := range curTokens {
			t := &curTokens[i]
			if !hasAt(pick(*t), t.text, p) {
				continue
			}
			e := p + len(t.text)
			if !t.symbol && e < len(low) && isWord(low[e]) {
				continue
			}
			right, rEnd = t, e
			break
		}
		// currency to the left
		q := start
		for q > 0 && isSpace(low[q-1]) {
			q--
		}
		for i := range curTokens {
			t := &curTokens[i]
			b := q - len(t.text)
			if t.after || !hasAt(pick(*t), t.text, b) {
				continue
			}
			if b > 0 && isWord(low[b-1]) && !isCJK(t.text[0]) && (!t.symbol || isWord(t.text[0])) {
				continue
			}
			left, lStart = t, b
			break
		}
		tok := right
		if left != nil && (right == nil || right.symbol || !left.symbol) {
			tok = left
		}
		if tok == nil {
			continue
		}
		a := Amount{Value: val, Code: tok.code, start: start, end: end}
		if tok == right {
			a.end = rEnd
		}
		if left != nil {
			a.start = lStart
		}
		if a.Code == "¥" {
			switch {
			case hasKana(text):
				a.Code = "JPY"
			default:
				a.Code, a.Ambiguous = "JPY", true
			}
		}
		out = append(out, a)
	}
	return out
}

func hasKana(s string) bool {
	for _, r := range s {
		if unicode.In(r, unicode.Hiragana, unicode.Katakana) {
			return true
		}
	}
	return false
}

// onlyMoney reports whether nothing but the amounts is left to translate.
func onlyMoney(text string, as []Amount) bool {
	rs := []rune(text)
	for _, a := range as {
		for i := a.start; i < a.end && i < len(rs); i++ {
			rs[i] = ' '
		}
	}
	for _, r := range rs {
		if unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

func formatNum(v float64) string {
	dec := 2
	if v > 0 && v < 0.1 {
		dec = 4
	}
	s := strconv.FormatFloat(v, 'f', dec, 64)
	in, fr, _ := strings.Cut(s, ".")
	var b strings.Builder
	for i, c := range in {
		if i > 0 && (len(in)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if strings.Trim(fr, "0") != "" {
		b.WriteString("." + fr)
	}
	return b.String()
}

// curSign is the sign written beside an amount. Currencies without a widely used one return "",
// and their name stands alone.
func curSign(code string) string {
	switch code {
	case "SAR":
		return "\u20c1"
	case "USD", "CAD", "AUD", "NZD", "HKD", "SGD", "TWD", "MXN":
		return "$"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	case "JPY", "CNY":
		return "¥"
	case "KRW":
		return "₩"
	case "TRY":
		return "₺"
	case "RUB":
		return "₽"
	case "INR":
		return "₹"
	case "PKR":
		return "₨"
	case "ILS":
		return "₪"
	case "VND":
		return "₫"
	case "THB":
		return "฿"
	case "PHP":
		return "₱"
	case "UAH":
		return "₴"
	}
	return ""
}
