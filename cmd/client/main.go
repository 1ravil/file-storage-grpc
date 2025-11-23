package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"file_storage_grpc/internal/client"
)

func main() {
	var (
		serverAddr = flag.String("server", "localhost:50051", "gRPC server address")
		action     = flag.String("action", "list", "Action: upload, download, list")
		file       = flag.String("file", "", "Path to file (upload) or remote filename (download)")
		output     = flag.String("output", "", "Local path for downloaded file")
	)
	flag.Parse()

	// ←←← Новый клиент
	c, err := client.New(*serverAddr)
	if err != nil {
		log.Fatalf("failed to connect to %s: %v", *serverAddr, err)
	}
	defer c.Close()

	switch *action {
	case "upload":
		if *file == "" {
			fmt.Println("usage: client -action=upload -file=/path/to/file")
			os.Exit(1)
		}
		if err := c.UploadFile(*file); err != nil {
			log.Fatalf("upload failed: %v", err)
		}
		fmt.Println("upload successful")

	case "download":
		if *file == "" || *output == "" {
			fmt.Println("usage: client -action=download -file=remote.txt -output=./local.txt")
			os.Exit(1)
		}
		if err := c.DownloadFile(*file, *output); err != nil {
			log.Fatalf("download failed: %v", err)
		}
		fmt.Println("download successful")

	case "list":
		if err := c.ListFiles(); err != nil {
			log.Fatalf("list failed: %v", err)
		}

	default:
		fmt.Println("unknown action:", *action)
		fmt.Println("available actions: upload, download, list")
		flag.Usage()
		os.Exit(1)
	}
}
