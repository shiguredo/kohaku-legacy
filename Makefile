.PHONY: all test build

all:
	go build -o bin/kohaku cmd/kohaku/main.go

build:
	GOOS=linux GOARCH=amd64 go build -o dist/kohaku_linux_amd64 cmd/kohaku/main.go
	GOOS=darwin GOARCH=amd64 go build -o dist/kohaku_darwin_amd64 cmd/kohaku/main.go
	GOOS=darwin GOARCH=arm64 go build -o dist/kohaku_darwin_arm64 cmd/kohaku/main.go
	gzip dist/*

test:
	go test -race -v
	go test -race ./db/test -v