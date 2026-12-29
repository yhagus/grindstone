package compare

import (
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"slices"
)

// y-prosemirror adds a hash to the key of a mark that may cover the same text
// twice, because a Yjs text holds one value per key.
var hashed = regexp.MustCompile(`^(.*)--[a-zA-Z0-9+/=]{8}$`)

func marksOf(formats map[string]any) []Mark {
	var marks []Mark
	for key, value := range formats {
		if m := hashed.FindStringSubmatch(key); m != nil {
			key = m[1]
		}
		attrs, _ := value.(map[string]any)
		marks = append(marks, Mark{Type: key, Attrs: present(attrs)})
	}
	sortMarks(marks)
	return marks
}

func formatsOf(marks []Mark) map[string]any {
	formats := map[string]any{}
	for _, mark := range marks {
		key := mark.Type
		if key == "discussion" {
			text, err := json.Marshal(mark)
			if err != nil {
				panic(err)
			}
			sum := sha256.Sum256(text)
			key += "--" + base64.StdEncoding.EncodeToString(sum[:])[:8]
		}
		attrs := mark.Attrs
		if attrs == nil {
			attrs = map[string]any{}
		}
		formats[key] = attrs
	}
	return formats
}

// present returns attrs without its null values, which y-prosemirror does not
// store in elements.
func present(attrs map[string]any) map[string]any {
	kept := map[string]any{}
	for key, value := range attrs {
		if value != nil {
			kept[key] = value
		}
	}
	return kept
}

func sortMarks(marks []Mark) {
	slices.SortFunc(marks, func(a, b Mark) int {
		x, _ := json.Marshal(a)
		y, _ := json.Marshal(b)
		return cmp.Compare(string(x), string(y))
	})
}
