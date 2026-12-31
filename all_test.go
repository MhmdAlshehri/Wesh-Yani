package main

import (
	"math"
	"strings"
	"testing"
	"time"
)

// Every currency's name in every language is understood, and so are its code and its Arabic-digit form.
func TestEveryCurrencyName(t *testing.T) {
	for _, c := range currencies {
		in := map[string]float64{"1,234.50 " + c.Code: 1234.5, c.Code + " 1,234.50": 1234.5, "The total is " + c.Code + " 750 today": 750}
		for _, l := range langs {
			n := text(l.Code, c.Ar, c.En)
			in["1,250 "+n] = 1250
			in["(1,250 "+n+")"] = 1250
			in[n+" 1,250"] = 1250
		}
		in["١٬٢٥٠ "+c.Ar] = 1250
		for s, want := range in {
			as := findMoney(s)
			if len(as) != 1 || as[0].Code != c.Code || as[0].Value != want || as[0].Ambiguous {
				t.Errorf("%s: %q gives %+v", c.Code, s, as)
			}
		}
	}
}

// Every pair converts, there and back, and no amount is shown as zero.
func TestEveryPair(t *testing.T) {
	old := rates
	defer func() { rates = old }()
	rates.At = time.Now().Unix()
	rates.Rates = map[string]float64{"USD": 1, "SAR": 3.75, "EUR": 0.85, "GBP": 0.74, "AED": 3.6725, "KWD": 0.307, "QAR": 3.64, "BHD": 0.376, "OMR": 0.3845, "EGP": 47.6, "JOD": 0.709, "TRY": 42.8,
		"RUB": 79, "JPY": 156, "CNY": 7.03, "KRW": 1445, "INR": 89.8, "PKR": 280, "MAD": 9.13, "DZD": 129.6, "TND": 2.9, "IQD": 1310, "LBP": 89500}
	n := 0
	for _, a := range currencies {
		for _, b := range currencies {
			for _, v := range []float64{1, 99.99, 5000, 1e9} {
				r, _, ok := convert(v, a.Code, b.Code)
				back, _, ok2 := convert(r, b.Code, a.Code)
				if !ok || !ok2 || math.Abs(back-v) > v*1e-9 || math.Abs(r-v*rates.Rates[b.Code]/rates.Rates[a.Code]) > r*1e-9 {
					t.Errorf("%v %s to %s: %v, back %v", v, a.Code, b.Code, r, back)
				}
				if s := formatNum(r); strings.Trim(s, "0.,") == "" {
					t.Errorf("%v %s to %s is shown as %s", v, a.Code, b.Code, s)
				}
				n++
			}
		}
	}
	t.Log(n, "conversions")
}

// The app's own texts, in every language, as samples: each sentence must be seen as its language.
func TestEveryLanguage(t *testing.T) {
	wrong, all, skipped := map[string]int{}, map[string]int{}, 0
	check := func(l, s string) {
		if strings.Contains(s, "Mohammad Saeed Alshehri") { // mostly a name
			return
		}
		if words := len(strings.Fields(s)); l != "ja" && l != "zh" && words < 5 || len([]rune(s)) < 12 {
			return
		}
		all[l]++
		if g := detect(s); g != l {
			wrong[l]++
			t.Logf("%s taken for %s: %q", l, g, s)
		}
		for _, target := range langs { // someone reading another language must always get a translation
			if l == "ja" && detect(s) == "zh" {
				continue // written with Chinese characters only: nothing tells it apart
			}
			if target.Code != l && sourceFor(s, target.Code) == target.Code {
				skipped++
				t.Errorf("%s left untranslated for %s: %q", l, target.Code, s)
			}
		}
	}
	name := func(m map[string]int, i int) string {
		for l, k := range m {
			if k == i {
				return l
			}
		}
		return ""
	}
	for en, x := range i18n {
		check("en", en)
		for i, s := range x {
			check(name(i18nOrder, i), s)
		}
		for i, s := range i18nMore[en] {
			check(name(moreOrder, i), s)
		}
	}
	for l, n := range all {
		if wrong[l]*20 > n {
			t.Errorf("%s: %d of %d wrong", l, wrong[l], n)
		}
	}
	t.Log(all, wrong)
}
