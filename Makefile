FILE ?= example.nik

run: build
	./nikium $(FILE)

build:
	go build -o nikium main.go

test:
	go test -v -race ./...

vet:
	go vet ./...

.PHONY: run build test vet
