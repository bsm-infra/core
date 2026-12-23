package utils

import "testing"

func TestFirstToUpper(t *testing.T) {
	cases := map[string]string{
		"":           "",
		"hello":      "Hello",
		"helloWorld": "HelloWorld",
		"中文abc":      "中文abc",
		"Éclair":     "Éclair",
		"a":          "A",
	}
	for in, want := range cases {
		if got := FirstToUpper(in); got != want {
			t.Fatalf("FirstToUpper(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidators(t *testing.T) {
	if !IsEmail("a.b@example.com") || IsEmail("bad@") {
		t.Fatal("IsEmail mismatch")
	}
	if !IsMobile("13800138000") || IsMobile("12345") {
		t.Fatal("IsMobile mismatch")
	}
	if !IsStrongPassword("Abcd1234") || IsStrongPassword("abcdefgh") {
		t.Fatal("IsStrongPassword mismatch")
	}
}

func TestJsonEscapeLineBreaks(t *testing.T) {
	in := "a\r\nb\nc\rd\te"
	if got := JsonEscape(in); got != "abcde" {
		t.Fatalf("JsonEscape = %q", got)
	}
}
