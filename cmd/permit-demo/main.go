package main

import (
	"context"
	"fmt"

	permitpool "example.com/ygw-go-09-01"
)

func main() {
	pool, _ := permitpool.NewPool(2)
	service, _ := permitpool.NewService(pool, permitpool.NewRegistry(), permitpool.NewPolicy([]string{"files.example"}, 1_000_000), permitpool.NewProgressLog())
	transfer, err := service.Start(context.Background(), permitpool.Request{ID: "demo-download", OwnerID: "demo-team", Host: "files.example", URL: "https://files.example/archive", Size: 8192, Tags: []string{"demo"}})
	if err != nil {
		panic(err)
	}
	fmt.Printf("granted %s range=[%d,%d) active=%d\n", transfer.Permit.RequestID, transfer.Permit.Start, transfer.Permit.End, len(pool.Snapshot()))
}
