#!/bin/sh

all: format build sha256sum

format:
	echo "Formatting all golang file."
	gofmt -w .
build:
	echo "Building Golang"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -v -a -installsuffix cgo -o .build/alidkms-go-kms-wrapping-linux-amd64 main.go
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -v -a -installsuffix cgo -o .build/alidkms-go-kms-wrapping-linux-arm64 main.go
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -v -a -installsuffix cgo -o .build/alidkms-go-kms-wrapping-darwin-amd64 main.go
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -v -a -installsuffix cgo -o .build/alidkms-go-kms-wrapping-darwin-arm64 main.go
sha256sum:
	echo "Building sha256sumGolang"
	sha256sum -b .build/alidkms-go-kms-wrapping-linux-amd64 | head -c 64 > .build/alidkms-go-kms-wrapping-linux-amd64.sha256sum
	sha256sum -b .build/alidkms-go-kms-wrapping-linux-arm64 | head -c 64 > .build/alidkms-go-kms-wrapping-linux-arm64.sha256sum
	sha256sum -b .build/alidkms-go-kms-wrapping-darwin-amd64 | head -c 64 > .build/alidkms-go-kms-wrapping-darwin-amd64.sha256sum
	sha256sum -b .build/alidkms-go-kms-wrapping-darwin-arm64 | head -c 64 > .build/alidkms-go-kms-wrapping-darwin-arm64.sha256sum
build-docker:
	docker buildx build --platform linux/amd64,linux/arm64  --tag ghcr.io/durianpay/alidkms-go-kms-wrappping:latest --push .
