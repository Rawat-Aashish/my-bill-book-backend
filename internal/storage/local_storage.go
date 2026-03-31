package storage

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"my-bill-book-backend/internal/config"

	"github.com/google/uuid"
)

type LocalStorageService struct {
	cfg config.UploadConfig
}

func NewLocalStorageService(cfg config.UploadConfig) *LocalStorageService {
	return &LocalStorageService{cfg: cfg}
}

func (s *LocalStorageService) MaxFileSizeBytes() int64 {
	return int64(s.cfg.MaxFileSizeMB) * 1024 * 1024
}

func (s *LocalStorageService) ValidateImageHeader(fileHeader *multipart.FileHeader) string {
	if fileHeader == nil || fileHeader.Size <= 0 {
		return "Image file is required"
	}
	if fileHeader.Size > s.MaxFileSizeBytes() {
		return fmt.Sprintf("Image size must be %d MB or less", s.cfg.MaxFileSizeMB)
	}

	extension := strings.ToLower(filepath.Ext(fileHeader.Filename))
	for _, allowed := range s.cfg.AllowedExtensions {
		if extension == strings.ToLower(strings.TrimSpace(allowed)) {
			return ""
		}
	}

	return "Image type is not supported"
}

func (s *LocalStorageService) SaveImage(fileHeader *multipart.FileHeader, directory string, filePrefix string) (string, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	normalizedDirectory := filepath.Join(s.cfg.RootDirectory, filepath.FromSlash(directory))
	if err := os.MkdirAll(normalizedDirectory, 0o755); err != nil {
		return "", err
	}

	extension := strings.ToLower(filepath.Ext(fileHeader.Filename))
	fileName := fmt.Sprintf("%s-%s%s", filePrefix, uuid.NewString(), extension)
	absolutePath := filepath.Join(normalizedDirectory, fileName)

	destinationFile, err := os.Create(absolutePath)
	if err != nil {
		return "", err
	}
	defer destinationFile.Close()

	if _, err := destinationFile.ReadFrom(file); err != nil {
		_ = os.Remove(absolutePath)
		return "", err
	}

	return buildPublicURL(s.cfg.PublicURLPrefix, directory, fileName), nil
}

func (s *LocalStorageService) DeleteFile(relativeURL string) error {
	trimmedURL := strings.TrimSpace(relativeURL)
	if trimmedURL == "" {
		return nil
	}

	trimmedPrefix := strings.TrimSuffix(s.cfg.PublicURLPrefix, "/")
	if trimmedPrefix != "" && strings.HasPrefix(trimmedURL, trimmedPrefix) {
		trimmedURL = strings.TrimPrefix(trimmedURL, trimmedPrefix)
	}
	trimmedURL = strings.TrimPrefix(trimmedURL, "/")

	absolutePath := filepath.Join(s.cfg.RootDirectory, filepath.FromSlash(trimmedURL))
	if err := os.Remove(absolutePath); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}

func buildPublicURL(prefix string, directory string, fileName string) string {
	cleanPrefix := strings.TrimRight(prefix, "/")
	cleanDirectory := strings.Trim(strings.ReplaceAll(directory, "\\", "/"), "/")
	if cleanDirectory == "" {
		return fmt.Sprintf("%s/%s", cleanPrefix, fileName)
	}

	return fmt.Sprintf("%s/%s/%s", cleanPrefix, cleanDirectory, fileName)
}

func UniquePrefix(base string) string {
	return fmt.Sprintf("%s-%d", base, time.Now().UTC().UnixNano())
}
