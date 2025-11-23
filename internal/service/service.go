package service

import (
	"context"
	"io"
	"time"

	"file_storage_grpc/internal/logger"
	"file_storage_grpc/internal/storage"
	"file_storage_grpc/pkg/pb"

	"golang.org/x/sync/semaphore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	pb.UnimplementedFileServiceServer
	storage     storage.Storage
	uploadSem   *semaphore.Weighted
	downloadSem *semaphore.Weighted
	listSem     *semaphore.Weighted
	logger      *logger.Logger
}

func New(
	storage storage.Storage,
	maxUpload, maxDownload, maxList int64,
	logger *logger.Logger,
) *Service {
	return &Service{
		storage:     storage,
		uploadSem:   semaphore.NewWeighted(maxUpload),
		downloadSem: semaphore.NewWeighted(maxDownload),
		listSem:     semaphore.NewWeighted(maxList),
		logger:      logger,
	}
}
func (s *Service) UploadFile(stream pb.FileService_UploadFileServer) error {
	if err := s.acquire(s.uploadSem); err != nil {
		return err
	}
	defer s.uploadSem.Release(1)

	ctx := stream.Context()
	if err := ctx.Err(); err != nil {
		return status.FromContextError(err).Err()
	}

	filename, data, err := s.receiveUpload(stream)
	if err != nil {
		return err
	}
	if err := s.validateUpload(filename, data); err != nil {
		return err
	}
	if err := s.storage.SaveFile(ctx, filename, data); err != nil {
		s.logger.Errorw("failed to save file", "filename", filename, "err", err)
		return status.Error(codes.Internal, "failed to save file")
	}

	return stream.SendAndClose(&pb.UploadResponse{
		Filename: filename,
		Size:     uint32(len(data)),
		Message:  "File uploaded successfully",
	})
}
func (s *Service) DownloadFile(req *pb.DownloadRequest, stream pb.FileService_DownloadFileServer) error {
	if err := s.acquire(s.downloadSem); err != nil {
		return err
	}
	defer s.downloadSem.Release(1)

	if req.Filename == "" {
		return status.Error(codes.InvalidArgument, "filename is required")
	}

	rc, err := s.storage.GetFileStream(stream.Context(), req.Filename)
	if err != nil {
		return status.Error(codes.NotFound, "file not found")
	}
	defer rc.Close()

	if err := stream.Send(&pb.DownloadResponse{
		Data: &pb.DownloadResponse_Info{Info: &pb.FileInfo{Filename: req.Filename}},
	}); err != nil {
		return err
	}

	return s.streamFile(stream, rc)
}

func (s *Service) ListFiles(ctx context.Context, _ *pb.ListRequest) (*pb.ListResponse, error) {
	if !s.listSem.TryAcquire(1) {
		return nil, status.Error(codes.ResourceExhausted, "too many concurrent list requests")
	}
	defer s.listSem.Release(1)

	files, err := s.storage.ListFiles(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list files")
	}

	resp := &pb.ListResponse{Files: make([]*pb.File, len(files))}
	for i, f := range files {
		resp.Files[i] = &pb.File{
			Filename:  f.Filename,
			CreatedAt: f.CreatedAt.Format(time.RFC3339),
			UpdatedAt: f.UpdatedAt.Format(time.RFC3339),
			Size:      uint64(f.Size),
		}
	}
	return resp, nil
}

func (s *Service) acquire(sem *semaphore.Weighted) error {
	if !sem.TryAcquire(1) {
		s.logger.Errorw("concurrent limit exceeded", "sem", sem)
		return status.Error(codes.ResourceExhausted, "too many concurrent requests")
	}
	return nil
}

func (s *Service) receiveUpload(stream pb.FileService_UploadFileServer) (filename string, data []byte, err error) {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return filename, data, nil
		}
		if err != nil {
			return "", nil, status.Error(codes.Internal, "failed to receive chunk")
		}
		switch v := req.Data.(type) {
		case *pb.UploadRequest_Info:
			filename = v.Info.Filename
		case *pb.UploadRequest_ChunkData:
			data = append(data, v.ChunkData...)
		}
	}
}

func (s *Service) validateUpload(filename string, data []byte) error {
	if filename == "" {
		return status.Error(codes.InvalidArgument, "filename is required")
	}
	if len(data) == 0 {
		return status.Error(codes.InvalidArgument, "empty file")
	}
	return nil
}

func (s *Service) streamFile(stream pb.FileService_DownloadFileServer, rc io.ReadCloser) error {
	buf := make([]byte, 64*1024)
	for {
		n, err := rc.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			return status.Error(codes.Internal, "read error")
		}
		if err := stream.Send(&pb.DownloadResponse{
			Data: &pb.DownloadResponse_ChunkData{ChunkData: buf[:n]},
		}); err != nil {
			return err
		}
	}
	return nil
}
