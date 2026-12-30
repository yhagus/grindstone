// Package backup stores one immutable directory per recovery point.
package backup

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"grindstone/internal/biz"
)

type Repository struct {
	dir    string
	aead   cipher.AEAD
	outbox [32]byte
	source *biz.Outbox
}

func New(dir, key, outbox string) (*Repository, error) {
	if dir == "" {
		return nil, errors.New("set BACKUP_DIR to a private staging directory")
	}
	secret, err := hex.DecodeString(key)
	if err != nil || len(secret) != 32 {
		return nil, errors.New("BACKUP_ENCRYPTION_KEY requires 32 random bytes encoded as hex")
	}
	other, err := hex.DecodeString(outbox)
	if err != nil || len(other) != 32 || bytes.Equal(secret, other) {
		return nil, errors.New("supply an independent OUTBOX_ENCRYPTION_KEY")
	}
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	source, err := biz.NewOutbox(other)
	if err != nil {
		return nil, err
	}
	return &Repository{dir: dir, source: source, aead: aead, outbox: sha256.Sum256(other)}, nil
}

type Manifest struct {
	Format        int
	Application   string
	Schema        int
	RecoveryPoint time.Time
	Settings      json.RawMessage
	Outbox        [32]byte
	Database      Part
	Objects       []Part
}

type Part struct {
	Key, ContentType string
	Size             int64
	SHA256           string
}

const chunkSize = 1 << 20

// Bind each chunk to its recovery point, part and position. The encrypted
// manifest authenticates the exact length and SHA-256 of every part.
func (r *Repository) seal(dir, id, name string, src io.Reader) (Part, error) {
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return Part{}, err
	}
	defer file.Close()
	hash := sha256.New()
	buf := make([]byte, chunkSize)
	var size int64
	for {
		n, err := io.ReadFull(src, buf)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return Part{}, err
		}
		if n == 0 {
			break
		}
		hash.Write(buf[:n])
		data := r.aead.Seal(nil, nil, buf[:n], label(id, name, size))
		if _, err := file.Write(data); err != nil {
			return Part{}, err
		}
		size += int64(n)
	}
	return Part{Size: size, SHA256: hex.EncodeToString(hash.Sum(nil))}, file.Close()
}

func label(id, name string, offset int64) []byte {
	return fmt.Appendf(nil, "%s/%s/%d", id, name, offset)
}
