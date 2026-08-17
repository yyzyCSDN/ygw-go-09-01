# Container verification

The image uses the official Go 1.23 base and keeps the full toolchain. It
downloads dependencies and builds the project before switching runtime module
access to `GOPROXY=off` and `GOSUMDB=off`.

```sh
docker build -f benzhi.Dockerfile -t ygw-go-09-01:benzhi .
docker run --rm ygw-go-09-01:benzhi go test ./...
```

`build_benzhi_docker.sh` defaults to amd64. Set `TARGET_PLATFORM=linux/arm64`
to build the arm64 variant.
