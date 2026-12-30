package main

import "testing"

func TestLinks(t *testing.T) {
	var got []string
	for _, l := range append(contacts(), credits()...) {
		got = append(got, l.url)
	}
	want := []string{"https://github.com/mhmdalshehri/Wesh-Yani", "https://github.com/mhmdalshehri/Wesh-Yani/issues", "https://x.com/I_SNRR", "https://ai.google.dev/gemma/terms", "https://www.exchangerate-api.com"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Error(got[i])
		}
	}
}

func TestSupport(t *testing.T) {
	old := support
	defer func() { support = old }()
	for in, want := range map[string]bool{"": false, "ko-fi.com/x": false, "http://x.com": false, "https://ko-fi.com/x": true} {
		if support = in; supportOn() != want {
			t.Errorf("%q", in)
		}
	}
}

func TestSupportPage(t *testing.T) {
	old, l := support, cfg.Target
	defer func() { support, cfg.Target = old, l }()
	support = "https://creators.sa/en/i_snrr/tip"
	for lang, want := range map[string]string{"ar": "https://creators.sa/ar/i_snrr/tip", "en": support, "ur": support} {
		if cfg.Target = lang; supportURL() != want {
			t.Error(lang, supportURL())
		}
	}
}

func TestNews(t *testing.T) {
	old := Config{Agreed: termsVersion}
	if !newsDue(old, false) {
		t.Error("someone who updated must see the page")
	}
	seen := old
	seen.Seen = newsFor
	if newsDue(seen, false) || newsDue(old, true) || newsDue(Config{}, false) {
		t.Error("shown to someone who has seen it, or who is new")
	}
}
