.PHONY: all generate go-buildtool
all: go-buildtool generate test

generate:
	go generate ./...

go-buildtool: buildtool.go
	CGO_ENABLED=0 go build -o go-buildtool buildtool.go

test:
	go test ./...
