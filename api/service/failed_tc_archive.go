package service

import (
	"errors"
	"log"
	"os"
	"path/filepath"
)

func archiveFailedTC(digest string, pdf []byte) {
	switch os.Getenv("ENV") {
	case "development", "testing", "production": // Only archive failed test cases in development, testing, and production environments.
	default:
		return
	}
	if err := writeFailedTC(digest, pdf); err != nil {
		log.Printf("Arsip TC %s gagal disimpan: %v", digest, err)
	}
}

func writeFailedTC(digest string, pdf []byte) error {
	dir := filepath.Join("failed-tc", "samples")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	target := filepath.Join(dir, digest+".pdf")
	if _, err := os.Lstat(target); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".capture-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(pdf)
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	// Publish only the complete PDF, even when two syncs see the same attachment.
	if err := os.Link(tmp.Name(), target); !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}
