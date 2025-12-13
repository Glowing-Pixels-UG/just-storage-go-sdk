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

	ctx := context.Background()

	// List with pagination
	limit := int64(50)
	offset := int64(0)

	for {
		response, err := client.List(ctx, sdk.ListOptions{
			Namespace: "models",
			TenantID:  "acme-corp",
			Limit:     &limit,
			Offset:    &offset,
		})
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Page (offset=%d, limit=%d):\n", offset, limit)
		for _, obj := range response.Objects {
			key := "N/A"
			if obj.Key != nil {
				key = *obj.Key
			}
			size := int64(0)
			if obj.SizeBytes != nil {
				size = *obj.SizeBytes
			}
			fmt.Printf("  - %s: %s (%d bytes, %s)\n",
				obj.ID, key, size, obj.Status)
		}

		fmt.Printf("Total: %d objects\n\n", response.Total)

		// Check if there are more pages
		if offset+limit >= int64(response.Total) {
			break
		}
		offset += limit
	}
}

