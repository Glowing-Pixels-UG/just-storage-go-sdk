package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/just-storage/go-sdk"
)

func main() {
	// Create client
	client, err := sdk.NewClientWithBearerToken(
		"http://localhost:8080",
		os.Getenv("STORAGE_TOKEN"),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Example 1: Upload from memory buffer
	fmt.Println("Uploading from memory buffer...")
	data := bytes.NewBufferString("Hello, JustStorage!")
	obj, err := client.Upload(ctx, data, sdk.UploadOptions{
		Namespace: "examples",
		TenantID:  "demo",
		Key:       "hello-world",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Uploaded: %s\n", obj.ID)

	// Example 2: Download to memory buffer
	fmt.Println("Downloading to memory buffer...")
	reader, metadata, err := client.Download(ctx, obj.ID, "demo")
	if err != nil {
		log.Fatal(err)
	}
	defer reader.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, reader); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Downloaded: %s\n", buf.String())
	fmt.Printf("Metadata: %d bytes, hash: %s\n", metadata.SizeBytes, metadata.ContentHash)

	// Example 3: Stream to stdout
	fmt.Println("Streaming to stdout...")
	reader2, _, err := client.Download(ctx, obj.ID, "demo")
	if err != nil {
		log.Fatal(err)
	}
	defer reader2.Close()

	if _, err := io.Copy(os.Stdout, reader2); err != nil {
		log.Fatal(err)
	}
	fmt.Println()
}

