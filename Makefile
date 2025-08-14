.PHONY: build lint

build:
	go build -o ./rsshub ./main.go

test:
#	go test -v -timeout 30s -run ^TestData$ rsshub/models
	go test -tags all -v ./...

lint:
	golangci-lint run