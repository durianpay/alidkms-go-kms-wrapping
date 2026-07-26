#!/bin/sh

all: format build

format:
	echo "Formatting all golang file."
	gofmt -w .
build:
	echo "Building Golang"
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -v -a -installsuffix cgo -o alidkms-go-kms-wrapping-linux-amd64 main.go
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -v -a -installsuffix cgo -o alidkms-go-kms-wrapping-linux-arm64 main.go
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -v -a -installsuffix cgo -o alidkms-go-kms-wrapping-darwin-amd64 main.go
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -v -a -installsuffix cgo -o alidkms-go-kms-wrapping-darwin-arm64 main.go
build-docker:
	docker buildx build --platform linux/amd64,linux/arm64 --tag ghcr.io/durianpay/alidkms-go-kms-wrappping --push .
