package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestMoney(t *testing.T) {
	for in, want := range map[string]string{
		"5000 yen": "JPY 5000", "5000 yuan": "CNY 5000", "5,000円": "JPY 5000", "¥5000": "JPY 5000 ?",
		"価格は¥5,000です": "JPY 5000", "$1,299.99": "USD 1299.99", "1.299,99 €": "EUR 1299.99", "USD 50": "USD 50", "USD50": "USD 50",
		"5000 ين ياباني": "JPY 5000", "٥٠٠٠ يوان": "CNY 5000", "$5 million deal": "USD 5e+06", "$5 miles": "USD 5",
		"try 5 times": "", "won 5 games": "", "5000 won": "KRW 5000", "TRY 500": "TRY 500", "500 TL": "TRY 500", "3万元": "CNY 30000", "2億円": "JPY 2e+08",
		"5 000 рублей": "RUB 5000", "5 millones de dólares": "USD 5e+06", "$50 CAD": "CAD 50", "$5 €6": "USD 5,EUR 6", "A$20": "AUD 20",
		"from $10 to $20.": "USD 10,USD 20", "RTX 5000": "", "2 lakh rupees": "INR 200000", "$0.123": "USD 0.123", "100 ريال قطري": "QAR 100", "in 2024, dollars fell": "",
		"$2.5k": "USD 2500", "500 रुपये": "INR 500", "500 روپے": "PKR 500", "iPhone 15": "", "5 users": "", "1.5 bn euros": "EUR 1.5e+09", "10 rubles": "RUB 10",
	} {
		var g []string
		for _, a := range findMoney(in) {
			s := fmt.Sprintf("%s %v", a.Code, a.Value)
			if a.Ambiguous {
				s += " ?"
			}
			g = append(g, s)
		}
		if got := strings.Join(g, ","); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
	for in, want := range map[string]bool{"5000 yen": true, "Price: $5": false, "$5 - $10": true, "5 millones de dólares": true} {
		if onlyMoney(in, findMoney(in)) != want {
			t.Errorf("onlyMoney %q", in)
		}
	}
}

func TestDetect(t *testing.T) {
	for in, want := range map[string]string{
		"The quick brown fox": "en", "Break a leg": "en", "Bonjour, comment allez-vous ?": "fr", "Le chat est sur la table": "fr", "¿Dónde está la biblioteca?": "es", "No hay mal que por bien no venga": "es",
		"Bugün hava çok güzel": "tr", "Привет, как дела": "ru", "こんにちは世界": "ja", "東京都に行きます": "ja", "今天天气很好": "zh", "मुझे हिंदी आती है": "hi",
		"آپ کیسے ہیں": "ur", "كيف حالك اليوم": "ar", "شكرا iPhone": "ar", "1234": "", "Click 设置 to continue": "en",
	} {
		if got := detect(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
	for in, want := range map[string]bool{"https://a.com/x": false, "me@x.com": false, "123": false, "hello": true, "猫": true, "a": false} {
		if worthTranslating(in) != want {
			t.Errorf("worth %q", in)
		}
	}
}

func TestTitle(t *testing.T) {
	// real Windows language IDs; de-DE falls back to English
	for id, want := range map[uint16]string{0x0401: "وش يعني؟ ظلل وترجم", 0x0409: "Wesh Yani: Highlight and Translate", 0x040C: "Wesh Yani: Surlignez et traduisez", 0x0C0A: "Wesh Yani: Selecciona y traduce", 0x0419: "Wesh Yani: Выдели и переведи",
		0x0411: "Wesh Yani: 選択して翻訳", 0x041F: "Wesh Yani: Seç ve çevir", 0x0804: "Wesh Yani: 选中即译", 0x0439: "Wesh Yani: चुनें और अनुवाद करें", 0x0420: "Wesh Yani: منتخب کریں اور ترجمہ کریں", 0x0407: "Wesh Yani: Highlight and Translate"} {
		if got := appTitle(id); got != want {
			t.Errorf("%#x: %s", id, got)
		}
	}
}
