package i18n

import "testing"

func TestParse(t *testing.T) {
	for tag, want := range map[string]Lang{"de-DE": German, "DE": German, "de_AT.UTF-8": German, "en-DE": English, "fr": English, "": English} {
		if got := Parse(tag); got != want {
			t.Errorf("Parse(%q) = %s, want %s", tag, got, want)
		}
	}
}

func TestFromAppleLanguages(t *testing.T) {
	cases := map[string]Lang{
		"(\n    \"en-DE\",\n    \"de-DE\"\n)\n": English,
		"(\n    \"de-DE\",\n    \"en-US\"\n)\n": German,
		"(\n    en\n)\n":                        English,
	}
	for output, want := range cases {
		got, ok := FromAppleLanguages(output)
		if !ok || got != want {
			t.Errorf("FromAppleLanguages(%q) = %s, %v; want %s", output, got, ok, want)
		}
	}
	if _, ok := FromAppleLanguages("()"); ok {
		t.Error("empty list should not count as a language")
	}
}

func TestT(t *testing.T) {
	text := Text{En: "%d items", De: "%d Einträge"}
	if got := English.T(text, 3); got != "3 items" {
		t.Errorf("English: %q", got)
	}
	if got := German.T(text, 3); got != "3 Einträge" {
		t.Errorf("German: %q", got)
	}
	if got := German.T(Text{En: "100%", De: "100 %"}); got != "100 %" {
		t.Errorf("text without arguments must not be formatted: %q", got)
	}
}
