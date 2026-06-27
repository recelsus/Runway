package watcher

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"runway/internal/config"
	"runway/internal/fsutil"
	"runway/internal/manifest"
	"runway/internal/runner"
)

var defaultIgnorePatterns = []string{
	"*.bak",
	"*.fixed",
	"*.tmp",
	"*.part",
}

type Watcher struct {
	cfg    config.Config
	logger *slog.Logger
	runner *runner.Runner
	seen   map[string]fileState
}

type fileState struct {
	size    int64
	modTime time.Time
}

func New(cfg config.Config, logger *slog.Logger) *Watcher {
	return &Watcher{
		cfg:    cfg,
		logger: logger,
		runner: runner.New(cfg.DataDir, cfg.DryRun, logger),
		seen:   map[string]fileState{},
	}
}

func (w *Watcher) Run(ctx context.Context) error {
	if err := w.ScanOnce(ctx); err != nil {
		w.logger.Warn("initial scan failed", slog.String("error", err.Error()))
	}

	ticker := time.NewTicker(w.cfg.ScanInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := w.ScanOnce(ctx); err != nil {
				w.logger.Warn("scan failed", slog.String("error", err.Error()))
			}
		}
	}
}

func (w *Watcher) ScanOnce(ctx context.Context) error {
	manifests, err := manifest.Discover(w.cfg.DataDir, w.cfg.ManifestName)
	if err != nil {
		return err
	}

	w.logger.Debug("manifests discovered", slog.Int("count", len(manifests)))
	for _, m := range manifests {
		if err := w.scanManifest(ctx, m); err != nil {
			w.logger.Warn("manifest scan failed",
				slog.String("manifest", m.Path),
				slog.String("error", err.Error()),
			)
		}
	}
	return nil
}

func (w *Watcher) scanManifest(ctx context.Context, m manifest.Manifest) error {
	watchDir, err := fsutil.EnsureInside(w.cfg.DataDir, m.WatchDir())
	if err != nil {
		return err
	}

	return filepath.WalkDir(watchDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".runway" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Base(path) == w.cfg.ManifestName {
			return nil
		}
		rel, err := filepath.Rel(watchDir, path)
		if err != nil {
			return err
		}
		if ignored(rel, m.Watch.Ignore) {
			return nil
		}
		if !matchesAny(rel, m.Watch.Patterns) {
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		state := fileState{size: info.Size(), modTime: info.ModTime()}
		if previous, ok := w.seen[path]; ok && previous == state {
			return nil
		}

		stable, err := fsutil.Stable(path, w.cfg.StableDelay)
		if err != nil {
			return err
		}
		if !stable {
			w.logger.Debug("file is not stable yet", slog.String("path", path))
			return nil
		}

		if err := w.runner.Run(ctx, m, path); err != nil {
			if errors.Is(err, runner.ErrSkipped) {
				return nil
			}
			w.seen[path] = state
			return err
		}
		w.seen[path] = state
		return nil
	})
}

func matchesAny(name string, patterns []string) bool {
	for _, pattern := range patterns {
		if matchPattern(name, pattern) {
			return true
		}
	}
	return false
}

func ignored(rel string, patterns []string) bool {
	all := make([]string, 0, len(defaultIgnorePatterns)+len(patterns))
	all = append(all, defaultIgnorePatterns...)
	all = append(all, patterns...)
	return matchesAny(rel, all)
}

func matchPattern(rel, pattern string) bool {
	rel = filepath.ToSlash(rel)
	base := filepath.Base(rel)
	pattern = filepath.ToSlash(pattern)

	if matched, err := filepath.Match(pattern, rel); err == nil && matched {
		return true
	}
	if matched, err := filepath.Match(pattern, base); err == nil && matched {
		return true
	}
	return false
}
