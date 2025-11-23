package storage

import (
	"context"
	"file_storage_grpc/internal/logger"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

type LocalStorage struct {
	basePath string
	mu       sync.RWMutex
	logger   *logger.Logger
}

type localReadCloser struct {
	*os.File
	unlock func()
	logger *logger.Logger
}

func (rc *localReadCloser) Close() error {
	defer rc.unlock()
	return rc.File.Close()
}

// NewLocalStorage создаёт локальное хранилище
func NewLocalStorage(basePath string, logger *logger.Logger) (*LocalStorage, error) {
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("mkdir %s: %w", basePath, err)
	}

	logger.Infow("local storage ready", "path", basePath)

	return &LocalStorage{
		basePath: basePath,
		logger:   logger,
	}, nil
}

func (ls *LocalStorage) SaveFile(ctx context.Context, filename string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	path := filepath.Join(ls.basePath, filename)

	ls.mu.Lock()
	defer ls.mu.Unlock()

	if err := os.WriteFile(path, data, 0644); err != nil {
		ls.logger.Errorw("save failed", "file", filename, "err", err)
		return err
	}

	ls.logger.Infow("file saved", "file", filename, "size", len(data))
	return nil
}

func (ls *LocalStorage) GetFileStream(ctx context.Context, filename string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	ls.mu.RLock()

	path := filepath.Join(ls.basePath, filename)
	f, err := os.Open(path)
	if err != nil {
		ls.mu.RUnlock()
		ls.logger.Errorw("open failed", "file", filename, "err", err)
		return nil, err
	}

	return &localReadCloser{
		File:   f,
		unlock: ls.mu.RUnlock,
		logger: ls.logger,
	}, nil
}

func (ls *LocalStorage) ListFiles(ctx context.Context) ([]FileMetadata, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	ls.mu.RLock()
	defer ls.mu.RUnlock()

	entries, err := os.ReadDir(ls.basePath)
	if err != nil {
		ls.logger.Errorw("readdir failed", "err", err)
		return nil, err
	}

	var files []FileMetadata
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue // пропускаем битые файлы
		}

		files = append(files, FileMetadata{
			Filename:  e.Name(),
			Size:      info.Size(),
			CreatedAt: info.ModTime(),
			UpdatedAt: info.ModTime(),
		})
	}

	ls.logger.Infow("list completed", "count", len(files))
	return files, nil
}

func (ls *LocalStorage) Close() error {
	ls.logger.Sync()
	return nil
}
