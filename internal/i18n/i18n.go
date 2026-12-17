package i18n

import (
	"fmt"
	"strings"
)

type Lang string

const (
	English Lang = "en"
	German  Lang = "de"
)

func Parse(tag string) Lang {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(tag)), "de") {
		return German
	}
	return English
}

func FromAppleLanguages(defaultsOutput string) (Lang, bool) {
	cleaned := strings.NewReplacer("(", " ", ")", " ", `"`, " ", ",", " ").Replace(defaultsOutput)
	fields := strings.Fields(cleaned)
	if len(fields) == 0 {
		return English, false
	}
	return Parse(fields[0]), true
}

type Text struct {
	En string
	De string
}

func (l Lang) T(text Text, args ...any) string {
	format := text.En
	if l == German {
		format = text.De
	}
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}
