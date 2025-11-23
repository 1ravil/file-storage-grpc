package storage

import (
	"fmt"

	"file_storage_grpc/internal/logger"
)

type Config struct {
	Type StorageType `env:"STORAGE_TYPE" envDefault:"local"`
	Path string      `env:"STORAGE_PATH" envDefault:"./storage/local"`
}

func NewFromConfig(cfg Config, logger *logger.Logger) (Storage, error) {
	switch cfg.Type {
	case LocalStorageType:
		return NewLocalStorage(cfg.Path, logger)
	default:
		return nil, fmt.Errorf("unsupported storage type: %s", cfg.Type)
	}
}
