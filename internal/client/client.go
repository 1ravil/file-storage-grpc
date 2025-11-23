package client

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"file_storage_grpc/pkg/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	client pb.FileServiceClient
	conn   *grpc.ClientConn
}

func New(serverAddr string) (*Client, error) {
	conn, err := grpc.Dial(serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", serverAddr, err)
	}

	return &Client{
		client: pb.NewFileServiceClient(conn),
		conn:   conn,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) UploadFile(localPath string) error {
	file, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("cannot open file %s: %w", localPath, err)
	}
	defer file.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := c.client.UploadFile(ctx)
	if err != nil {
		return fmt.Errorf("cannot create upload stream: %w", err)
	}

	_, filename := filepath.Split(localPath)

	if err := stream.Send(&pb.UploadRequest{
		Data: &pb.UploadRequest_Info{
			Info: &pb.FileInfo{Filename: filename},
		},
	}); err != nil {
		return fmt.Errorf("failed to send file info: %w", err)
	}

	buf := make([]byte, 128*1024)
	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read error: %w", err)
		}

		if err := stream.Send(&pb.UploadRequest{
			Data: &pb.UploadRequest_ChunkData{ChunkData: buf[:n]},
		}); err != nil {
			return fmt.Errorf("send chunk error: %w", err)
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}

	log.Printf("Uploaded: %s (%d bytes)", resp.Filename, resp.Size)
	return nil
}

// DownloadFile скачивает файл с сервера
func (c *Client) DownloadFile(remoteFilename, localPath string) error {
	stream, err := c.client.DownloadFile(context.Background(), &pb.DownloadRequest{
		Filename: remoteFilename,
	})
	if err != nil {
		return fmt.Errorf("cannot start download: %w", err)
	}

	f, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("cannot create local file: %w", err)
	}
	defer f.Close()

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("receive error: %w", err)
		}

		switch data := resp.Data.(type) {
		case *pb.DownloadResponse_ChunkData:
			if _, err := f.Write(data.ChunkData); err != nil {
				return fmt.Errorf("write error: %w", err)
			}
		}
	}

	log.Printf("Downloaded: %s → %s", remoteFilename, localPath)
	return nil
}

func (c *Client) ListFiles() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := c.client.ListFiles(ctx, &pb.ListRequest{})
	if err != nil {
		return fmt.Errorf("list failed: %w", err)
	}

	if len(resp.Files) == 0 {
		fmt.Println("No files in storage")
		return nil
	}

	fmt.Println("Files in storage:")
	fmt.Println("Filename                 | Size      | Created At           | Updated At")
	fmt.Println("-------------------------|-----------|----------------------|-------------------")
	for _, f := range resp.Files {
		fmt.Printf("%-24s | %-9d | %s | %s\n",
			f.Filename, f.Size, f.CreatedAt, f.UpdatedAt)
	}
	return nil
}
