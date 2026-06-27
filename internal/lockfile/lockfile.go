package lockfile

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var ErrLocked = errors.New("job is already locked")

type Lock struct {
	path string
}

type Metadata struct {
	Key        string    `json:"key"`
	Manifest   string    `json:"manifest"`
	Input      string    `json:"input"`
	PID        int       `json:"pid"`
	Hostname   string    `json:"hostname"`
	LockedAt   time.Time `json:"locked_at"`
	StaleAfter string    `json:"stale_after"`
}

func Acquire(dataDir, key, manifestPath, inputPath string, staleAfter time.Duration) (*Lock, error) {
	lockDir := filepath.Join(dataDir, ".runway", "locks")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		return nil, err
	}

	lockPath := filepath.Join(lockDir, hashKey(key)+".lock")
	for {
		file, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			if writeErr := writeMetadata(file, key, manifestPath, inputPath, staleAfter); writeErr != nil {
				_ = file.Close()
				_ = os.Remove(lockPath)
				return nil, writeErr
			}
			if closeErr := file.Close(); closeErr != nil {
				_ = os.Remove(lockPath)
				return nil, closeErr
			}
			return &Lock{path: lockPath}, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		if staleAfter <= 0 {
			return nil, ErrLocked
		}
		removed, err := removeIfStale(lockPath, staleAfter)
		if err != nil {
			return nil, err
		}
		if !removed {
			return nil, ErrLocked
		}
	}
}

func (l *Lock) Release() error {
	if l == nil || l.path == "" {
		return nil
	}
	err := os.Remove(l.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func writeMetadata(file *os.File, key, manifestPath, inputPath string, staleAfter time.Duration) error {
	hostname, _ := os.Hostname()
	metadata := Metadata{
		Key:        key,
		Manifest:   manifestPath,
		Input:      inputPath,
		PID:        os.Getpid(),
		Hostname:   hostname,
		LockedAt:   time.Now().UTC(),
		StaleAfter: staleAfter.String(),
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(metadata); err != nil {
		return fmt.Errorf("write lock metadata: %w", err)
	}
	return nil
}

func removeIfStale(path string, staleAfter time.Duration) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return true, nil
		}
		return false, err
	}
	if time.Since(info.ModTime()) < staleAfter {
		return false, nil
	}
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return true, nil
		}
		return false, err
	}
	return true, nil
}

func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
