package biz

import (
	"slices"
	"strconv"
	"strings"
)

// Language is a language the application writes to users in, as its ISO 639
// code. internal/mail has every mail in each of them.
type Language string

const (
	English    Language = "en"
	Indonesian Language = "id"
)

// DefaultLanguage is for users whose language is unknown or not supported.
const DefaultLanguage = English

// Languages returns the supported languages.
func Languages() []Language { return []Language{English, Indonesian} }

// PreferredLanguage returns the supported language that an Accept-Language
// header weighs highest, the first of them when several weigh the same, and
// DefaultLanguage when it names none. A region such as in "id-ID" does not
// matter, and an entry that cannot be read is skipped.
func PreferredLanguage(acceptLanguage string) Language {
	preferred, highest := DefaultLanguage, 0.0
	for entry := range strings.SplitSeq(strings.ToLower(acceptLanguage), ",") {
		tag, parameter, weighted := strings.Cut(entry, ";")
		weight := 1.0
		if weighted {
			value, _ := strings.CutPrefix(strings.TrimSpace(parameter), "q=")
			var err error
			if weight, err = strconv.ParseFloat(value, 64); err != nil {
				continue
			}
		}
		primary, _, _ := strings.Cut(strings.TrimSpace(tag), "-")
		if language := Language(primary); language.supported() && weight > highest {
			preferred, highest = language, weight
		}
	}
	return preferred
}

// OrDefault returns l, or DefaultLanguage when l is empty or not supported.
func (l Language) OrDefault() Language {
	if l.supported() {
		return l
	}
	return DefaultLanguage
}

func (l Language) supported() bool { return slices.Contains(Languages(), l) }
