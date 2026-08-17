# Download permit pool

This service validates download requests, normalizes byte ranges, enforces host
policy, allocates bounded permits, tracks active transfers, queues priority work,
records progress, supports batch starts, and exports operational snapshots.

Run the example with `go run ./cmd/permit-demo`.
