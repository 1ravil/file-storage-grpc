package storage_test

import (
	"context"
	"io"
	"testing"

	"file_storage_grpc/internal/logger"
	"file_storage_grpc/internal/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalStorage_Basic(t *testing.T) {
	dir := t.TempDir()
	log, _ := logger.New("error")
	ls, err := storage.NewLocalStorage(dir, log)
	require.NoError(t, err)
	defer ls.Close()

	ctx := context.Background()
	data := []byte("hello local storage")
	filename := "test.txt"

	err = ls.SaveFile(ctx, filename, data)
	require.NoError(t, err)

	rc, err := ls.GetFileStream(ctx, filename)
	require.NoError(t, err)
	defer rc.Close()

	got, err := io.ReadAll(rc)
	require.NoError(t, err)
	assert.Equal(t, data, got)
}

func TestLocalStorage_List(t *testing.T) {
	dir := t.TempDir()
	log, _ := logger.New("error")
	ls, err := storage.NewLocalStorage(dir, log)
	require.NoError(t, err)
	defer ls.Close()

	ctx := context.Background()
	files := map[string][]byte{
		"a.txt": []byte("aaa"),
		"b.jpg": []byte{1, 2, 3},
	}
	for name, data := range files {
		require.NoError(t, ls.SaveFile(ctx, name, data))
	}

	list, err := ls.ListFiles(ctx)
	require.NoError(t, err)
	assert.Len(t, list, 2)
}
