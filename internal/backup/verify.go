package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"grindstone/internal/version"
)

func validID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed.String() == id
}

// List includes incomplete or damaged copies so operators can inspect them.
func (r *Repository) List() ([]string, error) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, entry := range entries {
		if entry.IsDir() && validID(entry.Name()) {
			ids = append(ids, entry.Name())
		}
	}
	return ids, nil
}

// Inspect authenticates the manifest alone. Use Verify before recovery.
func (r *Repository) Inspect(id string) (Manifest, error) {
	var m Manifest
	if !validID(id) {
		return m, errors.New("invalid backup ID")
	}
	body, err := os.ReadFile(filepath.Join(r.dir, id, "manifest"))
	if err != nil {
		return m, errors.New("missing or unreadable manifest")
	}
	plain, err := r.aead.Open(nil, nil, body, []byte(id))
	if err != nil {
		return m, errors.New("corrupt manifest or incorrect BACKUP_ENCRYPTION_KEY")
	}
	if json.Unmarshal(plain, &m) != nil || m.RecoveryPoint.IsZero() || len(m.Settings) == 0 || m.Database.Size <= 0 {
		return Manifest{}, errors.New("invalid manifest")
	}
	return m, nil
}

func (r *Repository) Verify(id string) (Manifest, error) {
	m, err := r.Inspect(id)
	if err != nil {
		return Manifest{}, err
	}
	if m.Format != 1 || m.Application != version.Application {
		return Manifest{}, errors.New("incompatible backup format or application version")
	}
	if err := checkSchema(m.Schema); err != nil {
		return Manifest{}, err
	}
	if m.Outbox != r.outbox {
		return Manifest{}, errors.New("incorrect OUTBOX_ENCRYPTION_KEY")
	}
	if err := r.copyPart(id, "database", m.Database, io.Discard); err != nil {
		return Manifest{}, err
	}
	for i, p := range m.Objects {
		if err := r.copyPart(id, fmt.Sprintf("object-%d", i), p, io.Discard); err != nil {
			return Manifest{}, err
		}
	}
	return m, nil
}

func (r *Repository) copyPart(id, name string, p Part, dst io.Writer) error {
	file, err := os.Open(filepath.Join(r.dir, id, name))
	if err != nil {
		return fmt.Errorf("missing or unreadable %s", name)
	}
	defer file.Close()
	buf := make([]byte, chunkSize+r.aead.Overhead())
	hash := sha256.New()
	var size int64
	for {
		n, err := io.ReadFull(file, buf)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return fmt.Errorf("cannot read %s", name)
		}
		if n == 0 {
			break
		}
		data, err := r.aead.Open(buf[:0], nil, buf[:n], label(id, name, size))
		if err != nil {
			return fmt.Errorf("corrupt %s", name)
		}
		hash.Write(data)
		if _, err := dst.Write(data); err != nil {
			return err
		}
		size += int64(len(data))
	}
	if size != p.Size || hex.EncodeToString(hash.Sum(nil)) != p.SHA256 {
		return fmt.Errorf("corrupt %s: size or checksum mismatch", name)
	}
	return nil
}

// Recovery requires the same release and its complete set of migration files.
func checkSchema(schema int) error {
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil || len(files) == 0 {
		return errors.New("missing migrations: run from the application directory")
	}
	prefix, _, _ := strings.Cut(filepath.Base(files[len(files)-1]), "_")
	latest, err := strconv.Atoi(prefix)
	if err != nil || schema != latest {
		return errors.New("incompatible schema: check release and migration status")
	}
	return nil
}
