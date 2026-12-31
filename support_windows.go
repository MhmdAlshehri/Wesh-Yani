package main

import "strings"

// The support page: it says that giving is optional and brings nothing extra, and lists the ways to pay.

// support is the developer's donation page, as a full https address. While it is empty, nothing about support is shown.
// Only a build with the "nosupport" tag leaves it empty (support_off.go).
// Support must stay optional and unlock nothing: the Microsoft Store counts anything else as a purchase.
var support = supportPage

// supportURL is the page in Arabic for an Arabic interface, and in English for the others.
func supportURL() string {
	if uiLang() == "ar" {
		return strings.Replace(support, "/en/", "/ar/", 1)
	}
	return support
}

func supportOn() bool { return strings.HasPrefix(support, "https://") }

func supportText() []string {
	return []string{
		tr("الدعم اختياري، ومو مطلوب منك.", "Support is optional, and nobody expects it from you."),
		tr("وما يعطيك أي مزايا إضافية. البرنامج مجاني بالكامل للكل.", "It gives you no extra features. The app is totally free for everyone."),
		tr("دعواتكم وتمنياتكم لي بالتوفيق تكفي.", "Your prayers and good wishes for me are enough."),
	}
}

// payText names the ways to pay that the page takes, as names only: the logos belong to their owners.
func payText() string {
	if uiLang() == "ar" {
		return "مدى، فيزا، ماستركارد، Apple Pay، STC Pay"
	}
	return "Visa, Mastercard, mada, Apple Pay, STC Pay"
}
