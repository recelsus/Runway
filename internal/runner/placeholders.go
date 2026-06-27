package runner

import (
	"path/filepath"
	"strings"

	"runway/internal/manifest"
)

func render(value string, m manifest.Manifest, inputAbs string) string {
	inputRel, err := filepath.Rel(m.JobDir, inputAbs)
	if err != nil {
		inputRel = inputAbs
	}

	dirname := filepath.Dir(inputRel)
	basename := filepath.Base(inputRel)
	ext := filepath.Ext(basename)
	stem := strings.TrimSuffix(basename, ext)

	replacer := strings.NewReplacer(
		"{input}", filepath.ToSlash(inputRel),
		"{input_abs}", inputAbs,
		"{dirname}", filepath.ToSlash(dirname),
		"{basename}", basename,
		"{stem}", stem,
		"{ext}", ext,
		"{job_dir}", m.JobDir,
	)
	return replacer.Replace(value)
}
