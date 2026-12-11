.DEFAULT_GOAL := build

.PHONY: build test clean

build:
	go install ./...

test:
	go test ./... -count=1
	go vet ./...

clean:
	go clean ./...
