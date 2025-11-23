package config_test

import (
	"os"
	"testing"

	"file_storage_grpc/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_DefaultValues(t *testing.T) {
	for _, key := range []string{
		"SERVER_ADDRESS", "STORAGE_PATH", "MAX_UPLOAD_CONN",
		"MAX_DOWNLOAD_CONN", "MAX_LIST_CONN", "LOG_LEVEL",
	} {
		_ = os.Unsetenv(key)
	}

	cfg, err := config.Load()
	require.NoError(t, err)

	assert.Equal(t, ":50051", cfg.ServerAddress)
	assert.Equal(t, "./storage/local", cfg.StoragePath)
	assert.Equal(t, 10, cfg.MaxUploadConn)
	assert.Equal(t, 10, cfg.MaxDownloadConn)
	assert.Equal(t, 100, cfg.MaxListConn)
	assert.Equal(t, "info", cfg.LogLevel)
}

func TestLoad_FromEnv(t *testing.T) {
	t.Setenv("SERVER_ADDRESS", ":8080")
	t.Setenv("STORAGE_PATH", "/var/data")
	t.Setenv("MAX_UPLOAD_CONN", "5")
	t.Setenv("MAX_DOWNLOAD_CONN", "7")
	t.Setenv("MAX_LIST_CONN", "50")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := config.Load()
	require.NoError(t, err)

	assert.Equal(t, ":8080", cfg.ServerAddress)
	assert.Equal(t, "/var/data", cfg.StoragePath)
	assert.Equal(t, 5, cfg.MaxUploadConn)
	assert.Equal(t, 7, cfg.MaxDownloadConn)
	assert.Equal(t, 50, cfg.MaxListConn)
	assert.Equal(t, "debug", cfg.LogLevel)
}

func TestLoad_InvalidValues(t *testing.T) {
	t.Setenv("MAX_UPLOAD_CONN", "0")

	_, err := config.Load()
	assert.ErrorContains(t, err, "MAX_UPLOAD_CONN must be > 0")
}
