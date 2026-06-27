package fsutil

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func EnsureInside(root, path string) (string, error) {
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	pathAbs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(rootAbs, pathAbs)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes root: %s", path)
	}
	return pathAbs, nil
}

func Stable(path string, delay time.Duration) (bool, error) {
	first, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if delay > 0 {
		time.Sleep(delay)
	}
	second, err := os.Stat(path)
	if err != nil {
		return false, err
	}

	return first.Size() == second.Size() && first.ModTime().Equal(second.ModTime()), nil
}
