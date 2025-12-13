package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/just-storage/go-sdk"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "Usage: %s <object-id> <tenant-id> <output-path>\n", os.Args[0])
		os.Exit(1)
	}

	objectID := os.Args[1]
	tenantID := os.Args[2]
	outputPath := os.Args[3]

	// Create client
	client, err := sdk.NewClientWithBearerToken(
		"http://localhost:8080",
		os.Getenv("STORAGE_TOKEN"),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Download
	ctx := context.Background()
	reader, metadata, err := client.Download(ctx, objectID, tenantID)
	if err != nil {
		log.Fatal(err)
	}
	defer reader.Close()

	// Save to file
	output, err := os.Create(outputPath)
	if err != nil {
		log.Fatal(err)
	}
	defer output.Close()

	written, err := io.Copy(output, reader)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Downloaded successfully!\n")
	fmt.Printf("  Size: %d bytes\n", written)
	fmt.Printf("  Hash: %s\n", metadata.ContentHash)
	fmt.Printf("  Content-Type: %s\n", metadata.ContentType)
}

