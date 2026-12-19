package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func createBackup(sourceDir, backupDir string) (string, error) {
	if err := os.MkdirAll(backupDir, 0o750); err != nil {
		return "", err
	}
	name := fmt.Sprintf("server-%s.tar.gz", time.Now().UTC().Format("20060102T150405Z"))
	path := filepath.Join(backupDir, name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return "", err
	}
	gzipWriter := gzip.NewWriter(file)
	tarWriter := tar.NewWriter(gzipWriter)
	cleanSource, err := filepath.Abs(sourceDir)
	if err != nil {
		file.Close()
		return "", err
	}

	err = filepath.Walk(cleanSource, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == cleanSource {
			return nil
		}
		if info.Name() == ".git" || strings.HasSuffix(info.Name(), ".env") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(cleanSource, path)
		if err != nil {
			return err
		}
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		if err := tarWriter.WriteHeader(header); err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tarWriter, input)
		closeErr := input.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})

	tarCloseErr := tarWriter.Close()
	gzipCloseErr := gzipWriter.Close()
	fileCloseErr := file.Close()
	if err != nil {
		_ = os.Remove(path)
		return "", err
	}
	if tarCloseErr != nil {
		return "", tarCloseErr
	}
	if gzipCloseErr != nil {
		return "", gzipCloseErr
	}
	if fileCloseErr != nil {
		return "", fileCloseErr
	}
	return name, nil
}
