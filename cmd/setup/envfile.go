package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/joho/godotenv"
)

// placeholderPrefix starts every value of .env.example that setup replaces.
// Any other weak value belongs to the operator, so setup reports it instead.
const placeholderPrefix = "replace-me"

// secret is a setting that setup generates when it is missing.
type secret struct {
	key string
	// bytes is the amount of randomness, written as twice as many hex digits.
	bytes int
}

// secrets lists what setup generates. S3-compatible servers limit access keys
// to 20 characters and secret keys to 40.
var secrets = []secret{
	{"JWT_SECRET", 32},
	{"OUTBOX_ENCRYPTION_KEY", 32},
	{"DB_PASSWORD", 32},
	{"SEED_ADMIN_PASSWORD", 32},
	{"STORAGE_ACCESS_KEY", 10},
	{"STORAGE_SECRET_KEY", 20},
}

// parse reads the settings in content. The parser's own error quotes the
// content, so parse replaces it.
func parse(content []byte) (map[string]string, error) {
	values, err := godotenv.UnmarshalBytes(content)
	if err != nil {
		return nil, errors.New("cannot read .env: check its dotenv syntax, one KEY=value per line")
	}
	return values, nil
}

// fill returns content with a random value for each secret that is missing,
// empty or a placeholder, and the keys it filled. Every other byte stays.
func fill(content []byte) (filled []byte, keys []string, err error) {
	values, err := parse(content)
	if err != nil {
		return nil, nil, err
	}
	filled = content
	generated := map[string]string{}
	for _, s := range secrets {
		if value := values[s.key]; value != "" && !strings.HasPrefix(value, placeholderPrefix) {
			continue
		}
		random := make([]byte, s.bytes)
		rand.Read(random)
		generated[s.key] = hex.EncodeToString(random)
		filled = assign(filled, s.key, generated[s.key])
		keys = append(keys, s.key)
	}
	// assign works on lines, which a quoted value can span. Trust the result
	// only when the server would read the generated values.
	result, err := parse(filled)
	if err != nil {
		return nil, nil, err
	}
	for key, value := range generated {
		if result[key] != value {
			return nil, nil, fmt.Errorf("cannot replace %s in .env: write it as %s= on a line of its own", key, key)
		}
	}
	return filled, keys, nil
}

// assign sets key in content on its last line, the one that counts, or on a
// new line at the end.
func assign(content []byte, key, value string) []byte {
	line := regexp.MustCompile(`(?m)^([ \t]*(?:export[ \t]+)?` + key + `[ \t]*=)[ \t]*(?:"[^"\r\n]*"|'[^'\r\n]*'|[^\s"']*)`)
	matches := line.FindAllSubmatchIndex(content, -1)
	if len(matches) == 0 {
		out := bytes.Clone(content)
		if len(out) > 0 && !bytes.HasSuffix(out, []byte("\n")) {
			out = append(out, '\n')
		}
		return append(out, key+"="+value+"\n"...)
	}
	last := matches[len(matches)-1]
	afterEquals, afterValue := last[3], last[1]
	return bytes.Join([][]byte{content[:afterEquals], []byte(value), content[afterValue:]}, nil)
}

// save replaces the file at path in one step, so an interruption cannot lose
// the keys it held. Only the owner can open the result.
func save(path string, content []byte) error {
	// Keep a link that leads to the file in place.
	target, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		target = path
	} else if err != nil {
		return err
	}
	// CreateTemp makes the file private, and Git ignores the name.
	tmp, err := os.CreateTemp(filepath.Dir(target), ".env.setup-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // Gone already after a successful rename.
	_, err = tmp.Write(content)
	if err == nil {
		err = tmp.Sync()
	}
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}
