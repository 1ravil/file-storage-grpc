package service_test

import (
	"bytes"
	"context"
	"errors"
	"file_storage_grpc/internal/service"
	"io"
	"sync"
	"testing"
	"time"

	"file_storage_grpc/internal/logger"
	"file_storage_grpc/internal/storage"
	"file_storage_grpc/pkg/pb"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type testStorage struct {
	mu    sync.RWMutex
	files map[string][]byte
}

func newTestStorage() *testStorage {
	return &testStorage{files: make(map[string][]byte)}
}

func (s *testStorage) SaveFile(_ context.Context, filename string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[filename] = append([]byte(nil), data...)
	return nil
}

func (s *testStorage) GetFileStream(_ context.Context, filename string) (io.ReadCloser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, ok := s.files[filename]
	if !ok {
		return nil, errors.New("file not found")
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *testStorage) ListFiles(_ context.Context) ([]storage.FileMetadata, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var list []storage.FileMetadata
	for name, data := range s.files {
		list = append(list, storage.FileMetadata{
			Filename:  name,
			Size:      int64(len(data)),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})
	}
	return list, nil
}

func (s *testStorage) Close() error { return nil }

type errorStorage struct{}

func (*errorStorage) SaveFile(context.Context, string, []byte) error {
	return errors.New("storage error")
}
func (*errorStorage) GetFileStream(context.Context, string) (io.ReadCloser, error) {
	return nil, errors.New("not found")
}
func (*errorStorage) ListFiles(context.Context) ([]storage.FileMetadata, error) {
	return nil, errors.New("list error")
}
func (*errorStorage) Close() error { return nil }

type testUploadStream struct {
	requests []*pb.UploadRequest
	idx      int
	resp     *pb.UploadResponse
}

func newTestUploadStream(name string, data []byte) *testUploadStream {
	s := &testUploadStream{}
	s.requests = append(s.requests, &pb.UploadRequest{
		Data: &pb.UploadRequest_Info{Info: &pb.FileInfo{Filename: name}},
	})
	for i := 0; i < len(data); i += 1024 {
		end := i + 1024
		if end > len(data) {
			end = len(data)
		}
		s.requests = append(s.requests, &pb.UploadRequest{
			Data: &pb.UploadRequest_ChunkData{ChunkData: data[i:end]},
		})
	}
	return s
}

func (s *testUploadStream) Recv() (*pb.UploadRequest, error) {
	if s.idx >= len(s.requests) {
		return nil, io.EOF
	}
	req := s.requests[s.idx]
	s.idx++
	return req, nil
}

func (s *testUploadStream) SendAndClose(r *pb.UploadResponse) error {
	s.resp = r
	return nil
}

func (s *testUploadStream) Context() context.Context     { return context.Background() }
func (s *testUploadStream) SetHeader(metadata.MD) error  { return nil }
func (s *testUploadStream) SendHeader(metadata.MD) error { return nil }
func (s *testUploadStream) SetTrailer(metadata.MD)       {}
func (s *testUploadStream) SendMsg(any) error            { return nil }
func (s *testUploadStream) RecvMsg(any) error            { return nil }

type testDownloadStream struct {
	msgs []*pb.DownloadResponse
}

func (s *testDownloadStream) Send(m *pb.DownloadResponse) error {
	s.msgs = append(s.msgs, m)
	return nil
}

func (s *testDownloadStream) Context() context.Context     { return context.Background() }
func (s *testDownloadStream) SetHeader(metadata.MD) error  { return nil }
func (s *testDownloadStream) SendHeader(metadata.MD) error { return nil }
func (s *testDownloadStream) SetTrailer(metadata.MD)       {}
func (s *testDownloadStream) SendMsg(any) error            { return nil }
func (s *testDownloadStream) RecvMsg(any) error            { return nil }

func TestFileService_UploadFile_Success(t *testing.T) {
	storageMock := newTestStorage()
	log, _ := logger.New("info")
	svc := service.New(storageMock, 10, 10, 100, log)

	data := []byte("final test — всё работает")
	stream := newTestUploadStream("final.txt", data)

	err := svc.UploadFile(stream)
	require.NoError(t, err)
	assert.Equal(t, "final.txt", stream.resp.Filename)
	assert.Equal(t, uint32(len(data)), stream.resp.Size)
}

func TestFileService_DownloadFile_Success(t *testing.T) {
	storageMock := newTestStorage()
	log, _ := logger.New("info")
	svc := service.New(storageMock, 10, 10, 100, log)

	content := []byte("скачанный контент 100%")
	storageMock.files["file.txt"] = content

	stream := &testDownloadStream{}
	err := svc.DownloadFile(&pb.DownloadRequest{Filename: "file.txt"}, stream)
	require.NoError(t, err)

	var received []byte
	for _, msg := range stream.msgs {
		if chunk, ok := msg.Data.(*pb.DownloadResponse_ChunkData); ok {
			received = append(received, chunk.ChunkData...)
		}
	}
	assert.Equal(t, content, received)
}

func TestFileService_Integration_UploadThenDownload(t *testing.T) {
	storageMock := newTestStorage()
	log, _ := logger.New("info")
	svc := service.New(storageMock, 10, 10, 100, log)

	payload := []byte("интеграция — огонь")
	up := newTestUploadStream("int.txt", payload)
	require.NoError(t, svc.UploadFile(up))

	down := &testDownloadStream{}
	require.NoError(t, svc.DownloadFile(&pb.DownloadRequest{Filename: "int.txt"}, down))

	var got []byte
	for _, m := range down.msgs {
		if c, ok := m.Data.(*pb.DownloadResponse_ChunkData); ok {
			got = append(got, c.ChunkData...)
		}
	}
	assert.Equal(t, payload, got)
}

func TestFileService_ListFiles_Success(t *testing.T) {
	storageMock := newTestStorage()
	log, _ := logger.New("info")
	svc := service.New(storageMock, 10, 10, 100, log)

	storageMock.files["a.jpg"] = []byte{1, 2, 3}
	storageMock.files["b.png"] = []byte{4, 5, 6}

	resp, err := svc.ListFiles(context.Background(), &pb.ListRequest{})
	require.NoError(t, err)
	assert.Len(t, resp.Files, 2)
}

func TestFileService_UploadFile_EmptyFilename(t *testing.T) {
	storageMock := newTestStorage()
	log, _ := logger.New("info")
	svc := service.New(storageMock, 10, 10, 100, log)

	bad := &testUploadStream{
		requests: []*pb.UploadRequest{
			{Data: &pb.UploadRequest_Info{Info: &pb.FileInfo{Filename: ""}}},
		},
	}
	err := svc.UploadFile(bad)

	grpcStatus, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, grpcStatus.Code())
}

func TestFileService_DownloadFile_NotFound(t *testing.T) {
	storageMock := newTestStorage()
	log, _ := logger.New("info")
	svc := service.New(storageMock, 10, 10, 100, log)

	err := svc.DownloadFile(&pb.DownloadRequest{Filename: "nope.jpg"}, &testDownloadStream{})

	grpcStatus, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.NotFound, grpcStatus.Code())
}

func TestFileService_ListFiles_StorageError(t *testing.T) {
	log, _ := logger.New("info")
	svc := service.New(&errorStorage{}, 10, 10, 100, log)

	_, err := svc.ListFiles(context.Background(), &pb.ListRequest{})

	grpcStatus, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, grpcStatus.Code())
}
