package fagusbin

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

// unpack returns the path of the program below root, writing it first when it
// is missing or its content is not the expected one.
func unpack(root string) (string, error) {
	if len(packed) == 0 {
		return "", errors.New("fagusbin: no Fagus program for " + runtime.GOOS + "/" + runtime.GOARCH)
	}

	dir := filepath.Join(root, Version+"-"+sum[:min(12, len(sum))])
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("fagusbin: %w", err)
	}

	name := "fagus"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	target := filepath.Join(dir, name)
	if matches(target) {
		return target, nil
	}
	if err := write(target); err != nil {
		return "", fmt.Errorf("fagusbin: %w", err)
	}
	return target, nil
}

// matches reports whether the file at path has the content of the program.
func matches(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	return hex.EncodeToString(h.Sum(nil)) == sum
}

// write puts the program at target through a temporary file in the same
// folder, so target never holds a partly written program.
func write(target string) error {
	zr, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(target), "fagus-*.tmp")
	if err != nil {
		return err
	}
	// Both calls fail harmlessly after a successful close and rename.
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}()

	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmp, h), zr); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != sum {
		return fmt.Errorf("embedded program has SHA-256 %s, want %s", got, sum)
	}
	if err := os.Chmod(tmp.Name(), 0o700); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// A rename can fail when another process wrote target first, or when
	// Windows holds a running program. Either is fine if the content is right.
	if err := os.Rename(tmp.Name(), target); err != nil && !matches(target) {
		return err
	}
	return nil
}
