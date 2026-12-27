package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"
)

const maxInputBytes = 8 << 20

func readInput(ctx context.Context, path string) ([]byte, error) {
	if path == "" {
		return nil, usage("specify --input FILE or --input - for stdin")
	}
	var data []byte
	var err error
	// Stdin and named pipes may still be waiting for a writer on Ctrl+C.
	done := make(chan struct{})
	go func() {
		defer close(done)
		f := os.Stdin
		if path != "-" {
			f, err = os.Open(path)
			if err != nil {
				return
			}
			defer f.Close()
		}
		data, err = io.ReadAll(io.LimitReader(f, maxInputBytes+1))
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-done:
	}
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	if len(data) > maxInputBytes {
		return nil, usage("input exceeds 8 MiB")
	}
	if !utf8.Valid(data) {
		return nil, usage("input must be UTF-8")
	}
	return bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), nil
}

// Check destinations before making a billable request. O_EXCL below also
// protects against another process creating the same file during generation.
func ensureNew(path string) error {
	if path == "" || path == "-" {
		return usage("provide a file path for output")
	}
	_, err := os.Lstat(path)
	if err == nil {
		return fmt.Errorf("output already exists: %s", path)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.MkdirAll(filepath.Dir(path), 0o700)
}

func writeNew(path string, data []byte) error {
	if err := ensureNew(path); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
