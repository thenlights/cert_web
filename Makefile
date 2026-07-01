.PHONY: generate build run tidy

TEMPL := $(shell go env GOPATH)/bin/templ

generate:
	$(TEMPL) generate

build: generate
	go build -o bin/certweb ./cmd/server

run: generate
	go run ./cmd/server

tidy:
	go mod tidy
