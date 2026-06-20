.PHONY: build test clean

build:
	go build -o bin/tgx ./cmd/tgx

test:
	go test ./...

clean:
	rm -rf bin/
