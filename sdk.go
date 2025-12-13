// Package sdk provides a Go client for the JustStorage object storage service.
//
// The SDK provides a simple, type-safe interface for interacting with the storage API,
// supporting upload, download, list, and delete operations with streaming support.
//
// Example usage:
//
//	// Create a client with Bearer token authentication
//	client, err := sdk.NewClientWithBearerToken("http://localhost:8080", "your-jwt-token")
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	// Upload a file
//	file, err := os.Open("model.bin")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer file.Close()
//
//	obj, err := client.Upload(context.Background(), file, sdk.UploadOptions{
//		Namespace:    "models",
//		TenantID:     "acme-corp",
//		Key:          "llama-3.1-8b",
//		StorageClass: sdk.StorageClassHot,
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	fmt.Printf("Uploaded object: %s\n", obj.ID)
//
//	// Download the object
//	reader, metadata, err := client.Download(context.Background(), obj.ID, "acme-corp")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer reader.Close()
//
//	output, err := os.Create("downloaded.bin")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer output.Close()
//
//	if _, err := io.Copy(output, reader); err != nil {
//		log.Fatal(err)
//	}
//
//	fmt.Printf("Downloaded %d bytes, hash: %s\n", metadata.SizeBytes, metadata.ContentHash)
package sdk

