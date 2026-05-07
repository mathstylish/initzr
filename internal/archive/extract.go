package archive

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Extract decompresses a zip payload into destDir, preserving the directory
// structure returned by start.spring.io (which includes a baseDir root folder).
func Extract(data []byte, destDir string) error {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}

	absBase, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}

	for _, f := range r.File {
		if err := extractEntry(f, absBase); err != nil {
			return err
		}
	}
	return nil
}

func extractEntry(f *zip.File, absBase string) error {
	target := filepath.Join(absBase, f.Name)

	// Guard against zip-slip attacks.
	if !strings.HasPrefix(target, absBase+string(os.PathSeparator)) {
		return fmt.Errorf("illegal path in zip: %s", f.Name)
	}

	if f.FileInfo().IsDir() {
		return os.MkdirAll(target, 0755)
	}

	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}

	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode())
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, rc)
	return err
}
