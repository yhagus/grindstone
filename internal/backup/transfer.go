package backup

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Transfer publishes only a verified directory on a pre-mounted filesystem.
func (r *Repository) Transfer(id, destination string, retention time.Duration) error {
	if retention <= 0 {
		return errors.New("BACKUP_RETENTION must be positive")
	}
	local, err := os.Stat(r.dir)
	if err != nil {
		return err
	}
	remote, err := os.Stat(destination)
	if err != nil || !remote.IsDir() || os.SameFile(local, remote) {
		return errors.New("mount a separate BACKUP_REMOTE_DIR")
	}
	m, err := r.Inspect(id)
	if err != nil {
		return err
	}
	staged := *r
	staged.dir, err = os.MkdirTemp(destination, ".transferring-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staged.dir)
	dir := filepath.Join(staged.dir, id)
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	names := []string{"manifest", "database"}
	for i := range m.Objects {
		names = append(names, fmt.Sprintf("object-%d", i))
	}
	for _, name := range names {
		if err := transferFile(filepath.Join(r.dir, id, name), filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("copy %s: %w", name, err)
		}
	}
	if _, err := staged.Verify(id); err != nil {
		return err
	}
	if err := syncDir(dir); err != nil {
		return err
	}
	if err := os.Rename(dir, filepath.Join(destination, id)); err != nil {
		return err
	}
	// Persist the new directory entry before deleting older snapshots.
	if err := syncDir(destination); err != nil {
		return err
	}
	published := *r
	published.dir = destination
	cutoff := m.RecoveryPoint.Add(-retention)
	if err := errors.Join(r.prune(cutoff), published.prune(cutoff)); err != nil {
		return fmt.Errorf("verified copy published but pruning failed: %w", err)
	}
	return nil
}

// Only authenticated snapshots can expire. Use the transferred snapshot's
// clock so that retrying an older ID can never prune a newer recovery point.
func (r *Repository) prune(cutoff time.Time) error {
	ids, err := r.List()
	if err != nil {
		return err
	}
	for _, id := range ids {
		m, err := r.Inspect(id)
		if err != nil {
			return fmt.Errorf("inspect %s: %w", id, err)
		}
		if m.RecoveryPoint.Before(cutoff) {
			if err := os.RemoveAll(filepath.Join(r.dir, id)); err != nil {
				return err
			}
		}
	}
	return nil
}

func transferFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	return errors.Join(err, out.Close())
}

func syncDir(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
