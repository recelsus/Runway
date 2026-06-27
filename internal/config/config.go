package config

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	CommandRun        = "run"
	CommandInitSample = "init-sample"

	defaultDataDir      = "/data"
	defaultManifestName = "manifest.yml"
	defaultScanInterval = 2 * time.Second
	defaultStableDelay  = 2 * time.Second
)

type Config struct {
	Version      string
	Command      string
	DataDir      string
	ManifestName string
	ScanInterval time.Duration
	StableDelay  time.Duration
	Once         bool
	DryRun       bool
	LogLevel     string
}

func Load(version string, args []string) (Config, error) {
	cfg := Config{
		Version:      version,
		Command:      CommandRun,
		DataDir:      getenv("RUNWAY_DATA_DIR", defaultDataDir),
		ManifestName: getenv("RUNWAY_MANIFEST_NAME", defaultManifestName),
		ScanInterval: durationFromEnv("RUNWAY_SCAN_INTERVAL", defaultScanInterval),
		StableDelay:  durationFromEnv("RUNWAY_STABLE_DELAY", defaultStableDelay),
		LogLevel:     getenv("RUNWAY_LOG_LEVEL", "info"),
	}
	if len(args) > 0 && args[0] == CommandInitSample {
		cfg.Command = CommandInitSample
		args = args[1:]
	}

	fs := flag.NewFlagSet("runway", flag.ContinueOnError)
	fs.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "data directory to watch")
	fs.StringVar(&cfg.ManifestName, "manifest-name", cfg.ManifestName, "manifest file name")
	fs.DurationVar(&cfg.ScanInterval, "scan-interval", cfg.ScanInterval, "polling scan interval")
	fs.DurationVar(&cfg.StableDelay, "stable-delay", cfg.StableDelay, "delay used to confirm file stability")
	fs.BoolVar(&cfg.Once, "once", false, "scan once and exit")
	fs.BoolVar(&cfg.DryRun, "dry-run", false, "log commands without executing them")
	fs.StringVar(&cfg.LogLevel, "log-level", cfg.LogLevel, "log level: debug, info, warn, error")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	dataDir, err := filepath.Abs(cfg.DataDir)
	if err != nil {
		return Config{}, fmt.Errorf("resolve data dir: %w", err)
	}
	cfg.DataDir = dataDir

	if cfg.ManifestName == "" {
		return Config{}, fmt.Errorf("manifest name must not be empty")
	}
	if cfg.ScanInterval <= 0 {
		return Config{}, fmt.Errorf("scan interval must be positive")
	}
	if cfg.StableDelay < 0 {
		return Config{}, fmt.Errorf("stable delay must not be negative")
	}

	return cfg, nil
}

func getenv(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func durationFromEnv(name string, fallback time.Duration) time.Duration {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
