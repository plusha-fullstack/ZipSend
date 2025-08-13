package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type Archiver interface {
	CreateArchive(files []string, taskID, archiveDir string) (string, error)
}

type ZipArchiver struct{}

func NewZipArchiver() *ZipArchiver {
	return &ZipArchiver{}
}

func (a *ZipArchiver) CreateArchive(files []string, taskID, archiveDir string) (string, error) {
	if len(files) == 0 {
		return "", fmt.Errorf("no files to archive")
	}

	timestamp := time.Now().Unix()
	archiveName := fmt.Sprintf("archive_%s_%d.zip", taskID, timestamp)
	archivePath := filepath.Join(archiveDir, archiveName)

	archiveFile, err := os.Create(archivePath)
	if err != nil {
		return "", fmt.Errorf("failed to create archive file: %w", err)
	}
	defer archiveFile.Close()

	zipWriter := zip.NewWriter(archiveFile)
	defer zipWriter.Close()

	for _, filePath := range files {
		if err := a.addFileToArchive(zipWriter, filePath); err != nil {
			return "", fmt.Errorf("failed to add file %s to archive: %w", filePath, err)
		}
	}

	return archivePath, nil
}

func (a *ZipArchiver) addFileToArchive(zipWriter *zip.Writer, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return err
	}

	header, err := zip.FileInfoHeader(fileInfo)
	if err != nil {
		return err
	}

	header.Name = filepath.Base(filePath)
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}

	_, err = io.Copy(writer, file)
	return err
}
