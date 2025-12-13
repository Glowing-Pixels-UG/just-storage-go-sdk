package main

import (
	"context"
	"fmt"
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

	// Open file to upload
	file, err := os.Open("example.bin")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// Upload
	ctx := context.Background()
	obj, err := client.Upload(ctx, file, sdk.UploadOptions{
		Namespace:    "examples",
		TenantID:     "demo",
		Key:          "example-file",
		StorageClass: sdk.StorageClassHot,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Uploaded successfully!\n")
	fmt.Printf("  ID: %s\n", obj.ID)
	if obj.Key != nil {
		fmt.Printf("  Key: %s\n", *obj.Key)
	}
	if obj.SizeBytes != nil {
		fmt.Printf("  Size: %d bytes\n", *obj.SizeBytes)
	}
	if obj.ContentHash != nil {
		fmt.Printf("  Hash: %s\n", *obj.ContentHash)
	}
}

