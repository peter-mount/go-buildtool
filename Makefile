BUILDTOOL=go-buildtool

.PHONY: all generate test clean

all: $(BUILDTOOL) generate test

generate:
	go generate ./...

$(BUILDTOOL): buildtool.go
	CGO_ENABLED=0 go build -o $(BUILDTOOL) buildtool.go

test:
	go test ./...

clean:
	-rm $(BUILDTOOL)
