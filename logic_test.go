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
	// real Windows language IDs; nl-NL falls back to English
	for id, want := range map[uint16]string{0x0401: "وش يعني؟ ظلل وترجم", 0x0409: "Wesh Yani: Highlight and Translate", 0x040C: "Wesh Yani: Sélectionnez et traduisez", 0x0C0A: "Wesh Yani: Selecciona y traduce", 0x0419: "Wesh Yani: Выдели и переведи",
		0x0411: "Wesh Yani: 選択して翻訳", 0x041F: "Wesh Yani: Seç ve çevir", 0x0804: "Wesh Yani: 选中即译", 0x0439: "Wesh Yani: चुनें और अनुवाद करें", 0x0420: "Wesh Yani: منتخب کریں اور ترجمہ کریں", 0x0407: "Wesh Yani: Markieren und übersetzen", 0x0412: "Wesh Yani: 선택하고 번역", 0x0413: "Wesh Yani: Highlight and Translate"} {
		if got := appTitle(id); got != want {
			t.Errorf("%#x: %s", id, got)
		}
	}
}

func TestOddMoney(t *testing.T) {
	for in, want := range map[string]string{
		"12.750 KWD": "KWD 12.75", "1.500 د.ك": "KWD 1.5", "1,500 KWD": "KWD 1500", "OMR 3.500": "OMR 3.5", "1.250.000 KWD": "KWD 1.25e+06", "1.500 €": "EUR 1500",
		"١٫٢٥٠ ريال": "SAR 1.25", "١٬٢٥٠ ريال": "SAR 1250", "١٬٢٥٠٫٧٥ ريال": "SAR 1250.75",
		"1万5000円": "JPY 15000", "2万5千円": "JPY 25000", "3億5000万円": "JPY 3.5e+08", "3만원": "KRW 30000", "3만 5천원": "KRW 35000", "1万5,000円と200円": "JPY 15000,JPY 200", "3万元": "CNY 30000",
		"CHF 1’234.50": "CHF 1234.5", "50 usd": "USD 50", "50 sar": "SAR 50", "SR 500": "SAR 500", "500 SR": "SAR 500", "KD 5": "KWD 5", "100 Dhs": "AED 100",
		"MX$200": "MXN 200", "￦5,000": "KRW 5000", "1,5 Mio. €": "EUR 1.5e+06", "5 won medals": "", "team won 5": "", "5 mad dogs": "", "5 try": "", "5 srb": "", "5 user": "",
	} {
		var g []string
		for _, a := range findMoney(in) {
			g = append(g, fmt.Sprintf("%s %v", a.Code, a.Value))
		}
		if got := strings.Join(g, ","); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"안녕하세요": "ko", "สวัสดี": "th", "Καλημέρα": "el", "שלום": "he"} {
		if got := detect(in); got != want || langOf(got).Code != want {
			t.Errorf("%q: %q", in, got)
		}
	}
	for in, want := range map[string]bool{"example.com/page": false, "report.pdf": false, "e.g.": true, "and/or": true, "U.S.": true, "end.Next": false, "3.5kg": true} {
		if worthTranslating(in) != want {
			t.Errorf("worth %q", in)
		}
	}
}

func FuzzText(f *testing.F) {
	for _, s := range []string{"1万5000円", "3만 5천원", "$1,2.3.4 €", "１万", "İ 5 TL", "1万億万5", "\xff5$", "٫٥ ريال"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		as := findMoney(s)
		onlyMoney(s, as)
		n := len([]rune(s))
		for _, a := range as {
			if a.start < 0 || a.end > n || a.start > a.end || !(a.Value > 0) {
				t.Fatalf("%q %+v", s, a)
			}
			formatNum(a.Value)
		}
		detect(s)
		worthTranslating(s)
	})
}

func TestNewLanguages(t *testing.T) {
	for in, want := range map[string]string{
		"안녕하세요": "ko", "Guten Tag, wie geht es Ihnen?": "de", "Danke schön": "de", "Ich komme morgen nicht": "de", "Straße": "de", "Mr. Müller is here for the meeting": "en", "die for you": "en", "It was in the war": "en",
		"Muito obrigado": "pt", "São Paulo é uma cidade": "pt", "Não sei onde está o livro": "pt", "Bom dia, como está?": "pt", "¿Cómo está usted?": "es", "El libro está en la mesa": "es", "Está en casa": "es",
		"Selamat pagi": "id", "Saya tidak bisa datang besok": "id", "Terima kasih banyak": "id", "Harga ini sudah termasuk pajak": "id",
		"سلام، حال شما چطور است؟": "fa", "این کتاب خوب است": "fa", "من نمی‌دانم کجاست، لطفا کمک کنید": "fa", "کیا حال ہے": "ur", "میں پاکستان سے ہوں": "ur", "خوش آمدید": "fa", "هذا كتاب جديد من الشركة": "ar", "وش السالفة يا رجال": "ar", "وين رايحين اليوم": "ar",
		"Ça va?": "fr", "C'est très bien": "fr", "İyi günler": "tr", "Günaydın": "tr", "Ne zaman geliyorsun?": "tr", "The meeting is at 5": "en", "Invoice total due": "en",
	} {
		if got := detect(in); got != want {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
	for _, l := range langs {
		if tagline(l.Code) == "" || l.Code != "en" && text(l.Code, "x", "Save") == "Save" {
			t.Errorf("%s has no interface texts", l.Code)
		}
	}
}

func TestDirhams(t *testing.T) {
	for in, want := range map[string]string{
		"200 DH": "AED?", "200 dirhams": "AED?", "200 درهم": "AED?", "200 Moroccan dirham": "MAD", "200 درهم مغربي": "MAD", "200 MAD": "MAD", "200 dirhams marocains": "MAD", "200 درهم إماراتي": "AED", "AED 200": "AED", "200 UAE dirhams": "AED",
		"500 دينار جزائري": "DZD", "500 DA": "DZD", "20 دينار تونسي": "TND", "20,500 TND": "TND", "25000 دينار عراقي": "IQD", "90000 ليرة لبنانية": "LBP", "90,000 LBP": "LBP", "50 ليرة تركية": "TRY",
		"Rp 50.000": "IDR", "50.000 rupiah": "IDR", "50 달러": "USD", "20 Euro": "EUR", "100 Pfund": "GBP", "5 real people": "", "5 DAYS": "",
	} {
		g := ""
		for _, a := range findMoney(in) {
			g += a.Code
			if a.Ambiguous {
				g += "?"
			}
		}
		if g != want {
			t.Errorf("%q: got %q want %q", in, g, want)
		}
	}
}
