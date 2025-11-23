package storage

import (
	"context"
	"io"
	"time"
)

type FileMetadata struct {
	Filename  string    `json:"filename"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Size      int64     `json:"size"`
}

type Storage interface {
	SaveFile(ctx context.Context, filename string, data []byte) error
	GetFileStream(ctx context.Context, filename string) (io.ReadCloser, error)
	ListFiles(ctx context.Context) ([]FileMetadata, error)
	Close() error
}

type StorageType string

const (
	LocalStorageType StorageType = "local"
)
