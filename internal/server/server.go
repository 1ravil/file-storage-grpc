package server

import (
	"fmt"
	"net"

	"file_storage_grpc/internal/config"
	"file_storage_grpc/internal/logger"
	"file_storage_grpc/internal/service"
	"file_storage_grpc/internal/storage"
	"file_storage_grpc/pkg/pb"

	"google.golang.org/grpc"
)

type Server struct {
	grpcServer *grpc.Server
	address    string
	logger     *logger.Logger
}

func NewServer(cfg *config.Config, logger *logger.Logger) (*Server, error) {
	fileStorage, err := storage.NewFromConfig(storage.Config{
		Type: storage.LocalStorageType,
		Path: cfg.StoragePath,
	}, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage: %w", err)
	}
	svc := service.New(
		fileStorage,
		int64(cfg.MaxUploadConn),
		int64(cfg.MaxDownloadConn),
		int64(cfg.MaxListConn),
		logger,
	)
	grpcServer := grpc.NewServer()
	pb.RegisterFileServiceServer(grpcServer, svc)

	return &Server{
		grpcServer: grpcServer,
		address:    cfg.ServerAddress,
		logger:     logger,
	}, nil
}

func (s *Server) Start() error {
	lis, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	s.logger.Infow("Server started successfully",
		"address", s.address,
	)

	if err := s.grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}

func (s *Server) Stop() {
	s.logger.Info("Shutting down server gracefully")
	s.grpcServer.GracefulStop()
	s.logger.Info("Server stopped")
}
