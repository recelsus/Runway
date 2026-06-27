package sample

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const sampleDirName = "sample"

const manifestContent = `name: sample
watch:
  path: import
  patterns:
    - "*.txt"
  ignore:
    - "*.bak"
    - "*.tmp"
command:
  run: "./scripts/process.sh"
  args:
    - "{input}"
    - "export/{basename}"
after:
  move_input_to: "{input}.bak"
requirements:
  commands:
    - sh
lock:
  mode: file
  stale_after: 1h
concurrency: 1
`

const scriptContent = `#!/bin/sh
set -eu

input="$1"
output="$2"

mkdir -p "$(dirname "$output")"

{
  echo "processed by runway sample"
  echo "time: $(date -u '+%Y-%m-%dT%H:%M:%SZ')"
  echo "input: $input"
  echo
  cat "$input"
} > "$output"
`

const readmeContent = `# sample

このディレクトリは Runway のサンプルジョブです。

` + "`import/*.txt`" + ` にファイルを置くと、` + "`scripts/process.sh`" + ` が実行されます。

処理に成功すると、入力ファイルは ` + "`*.bak`" + ` にリネームされ、` + "`export/`" + ` に処理結果が作成されます。
`

type Result struct {
	Path    string
	Created bool
}

func Create(dataDir string) (Result, error) {
	sampleDir := filepath.Join(dataDir, sampleDirName)
	if _, err := os.Stat(sampleDir); err == nil {
		return Result{Path: sampleDir, Created: false}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return Result{}, err
	}

	if err := os.MkdirAll(filepath.Join(sampleDir, "import"), 0o755); err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(filepath.Join(sampleDir, "export"), 0o755); err != nil {
		return Result{}, err
	}
	if err := os.MkdirAll(filepath.Join(sampleDir, "scripts"), 0o755); err != nil {
		return Result{}, err
	}

	files := []struct {
		path string
		body string
		mode os.FileMode
	}{
		{path: filepath.Join(sampleDir, "manifest.yml"), body: manifestContent, mode: 0o644},
		{path: filepath.Join(sampleDir, "scripts", "process.sh"), body: scriptContent, mode: 0o755},
		{path: filepath.Join(sampleDir, "README.md"), body: readmeContent, mode: 0o644},
		{path: filepath.Join(sampleDir, "import", "hello.txt"), body: "hello from runway sample\n", mode: 0o644},
	}

	for _, file := range files {
		if err := os.WriteFile(file.path, []byte(file.body), file.mode); err != nil {
			return Result{}, fmt.Errorf("write %s: %w", file.path, err)
		}
	}

	return Result{Path: sampleDir, Created: true}, nil
}
