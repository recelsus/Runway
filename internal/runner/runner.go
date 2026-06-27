package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"runway/internal/fsutil"
	"runway/internal/lockfile"
	"runway/internal/manifest"
)

var ErrSkipped = errors.New("job skipped")

type Runner struct {
	dataDir string
	dryRun  bool
	logger  *slog.Logger
	mu      sync.Mutex
	running map[string]struct{}
}

func New(dataDir string, dryRun bool, logger *slog.Logger) *Runner {
	return &Runner{
		dataDir: dataDir,
		dryRun:  dryRun,
		logger:  logger,
		running: map[string]struct{}{},
	}
}

func (r *Runner) Run(ctx context.Context, m manifest.Manifest, inputAbs string) error {
	key := jobKey(m, inputAbs)
	if !r.markRunning(key) {
		r.logger.Debug("job is already running in this process",
			slog.String("manifest", m.Path),
			slog.String("input", inputAbs),
		)
		return ErrSkipped
	}
	defer r.unmarkRunning(key)

	if m.Lock.Mode == "file" && !r.dryRun {
		staleAfter, err := time.ParseDuration(m.Lock.StaleAfter)
		if err != nil {
			return fmt.Errorf("parse lock.stale_after: %w", err)
		}
		lock, err := lockfile.Acquire(r.dataDir, key, m.Path, inputAbs, staleAfter)
		if err != nil {
			if errors.Is(err, lockfile.ErrLocked) {
				r.logger.Debug("job is already locked by another process",
					slog.String("manifest", m.Path),
					slog.String("input", inputAbs),
				)
				return ErrSkipped
			}
			return err
		}
		defer func() {
			if err := lock.Release(); err != nil {
				r.logger.Warn("failed to release lock",
					slog.String("manifest", m.Path),
					slog.String("input", inputAbs),
					slog.String("error", err.Error()),
				)
			}
		}()
	}

	for _, command := range m.Requirements.Commands {
		if _, err := exec.LookPath(command); err != nil {
			return fmt.Errorf("required command not found: %s", command)
		}
	}

	run := render(m.Command.Run, m, inputAbs)
	args := make([]string, 0, len(m.Command.Args))
	for _, arg := range m.Command.Args {
		args = append(args, render(arg, m, inputAbs))
	}

	r.logger.Info("running job",
		slog.String("manifest", m.Path),
		slog.String("input", inputAbs),
		slog.String("command", run),
		slog.Any("args", args),
	)

	if r.dryRun {
		return nil
	}

	started := time.Now()
	cmd := exec.CommandContext(ctx, run, args...)
	cmd.Dir = m.JobDir

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	duration := time.Since(started)
	exitCode := 0
	if cmd.ProcessState != nil {
		exitCode = cmd.ProcessState.ExitCode()
	}

	attrs := []slog.Attr{
		slog.String("manifest", m.Path),
		slog.String("input", inputAbs),
		slog.Int("exit_code", exitCode),
		slog.Duration("duration", duration),
	}
	if stdout.Len() > 0 {
		attrs = append(attrs, slog.String("stdout", stdout.String()))
	}
	if stderr.Len() > 0 {
		attrs = append(attrs, slog.String("stderr", stderr.String()))
	}

	if err != nil {
		r.logger.LogAttrs(ctx, slog.LevelError, "job failed", attrs...)
		return err
	}

	r.logger.LogAttrs(ctx, slog.LevelInfo, "job succeeded", attrs...)
	return r.afterSuccess(m, inputAbs)
}

func (r *Runner) markRunning(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.running[key]; ok {
		return false
	}
	r.running[key] = struct{}{}
	return true
}

func (r *Runner) unmarkRunning(key string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.running, key)
}

func jobKey(m manifest.Manifest, inputAbs string) string {
	return m.Path + "\x00" + inputAbs
}

func (r *Runner) afterSuccess(m manifest.Manifest, inputAbs string) error {
	if m.After.MoveInputTo == "" {
		return nil
	}

	target := render(m.After.MoveInputTo, m, inputAbs)
	if !filepath.IsAbs(target) {
		target = filepath.Join(m.JobDir, target)
	}
	targetAbs, err := fsutil.EnsureInside(r.dataDir, target)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(targetAbs), 0o755); err != nil {
		return err
	}
	return os.Rename(inputAbs, targetAbs)
}
