package manifest

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Manifest struct {
	Name         string       `yaml:"name"`
	Watch        Watch        `yaml:"watch"`
	Command      Command      `yaml:"command"`
	After        After        `yaml:"after"`
	Requirements Requirements `yaml:"requirements"`
	Lock         Lock         `yaml:"lock"`
	Concurrency  int          `yaml:"concurrency"`

	JobDir string `yaml:"-"`
	Path   string `yaml:"-"`
}

type Watch struct {
	Path     string   `yaml:"path"`
	Patterns []string `yaml:"patterns"`
	Ignore   []string `yaml:"ignore"`
}

type Command struct {
	Run  string   `yaml:"run"`
	Args []string `yaml:"args"`
}

type After struct {
	MoveInputTo string `yaml:"move_input_to"`
}

type Requirements struct {
	Commands []string `yaml:"commands"`
}

type Lock struct {
	Mode       string `yaml:"mode"`
	StaleAfter string `yaml:"stale_after"`
}

func Discover(dataDir, manifestName string) ([]Manifest, error) {
	var manifests []Manifest
	err := filepath.WalkDir(dataDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".runway" {
			return filepath.SkipDir
		}
		if entry.IsDir() || entry.Name() != manifestName {
			return nil
		}

		loaded, err := Load(path)
		if err != nil {
			return fmt.Errorf("load manifest %s: %w", path, err)
		}
		manifests = append(manifests, loaded)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return manifests, nil
}

func Load(path string) (Manifest, error) {
	file, err := os.Open(path)
	if err != nil {
		return Manifest{}, err
	}
	defer file.Close()

	var m Manifest
	if err := yaml.NewDecoder(file).Decode(&m); err != nil {
		return Manifest{}, err
	}

	m.Path = path
	m.JobDir = filepath.Dir(path)
	if m.Watch.Path == "" {
		m.Watch.Path = "."
	}
	if len(m.Watch.Patterns) == 0 {
		m.Watch.Patterns = []string{"*"}
	}
	if m.Concurrency <= 0 {
		m.Concurrency = 1
	}
	if m.Lock.Mode == "" {
		m.Lock.Mode = "file"
	}
	if m.Lock.StaleAfter == "" {
		m.Lock.StaleAfter = "1h"
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func (m Manifest) Validate() error {
	if m.Command.Run == "" {
		return fmt.Errorf("command.run is required")
	}
	for _, pattern := range m.Watch.Patterns {
		if pattern == "" {
			return fmt.Errorf("watch.patterns must not include empty values")
		}
	}
	for _, pattern := range m.Watch.Ignore {
		if pattern == "" {
			return fmt.Errorf("watch.ignore must not include empty values")
		}
	}
	switch m.Lock.Mode {
	case "file", "none":
	default:
		return fmt.Errorf("lock.mode must be file or none")
	}
	return nil
}

func (m Manifest) WatchDir() string {
	return filepath.Join(m.JobDir, m.Watch.Path)
}
