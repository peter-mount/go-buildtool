
all:
	go generate ./...
	CGO_ENABLED=0 go build -o go-buildtool buildtool.go
