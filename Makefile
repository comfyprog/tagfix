.PHONY: build test clean

build:
	go build -o bin/tagfix .

test:
	go test ./...

clean:
	rm -rf bin/
