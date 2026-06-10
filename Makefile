# cycle — build, lint, and test.
BINARY := cycle

.PHONY: all build test lint check clean

all: build

# Build the cycle binary.
build:
	go build -o $(BINARY) .

# Build the binary and run the full suite: unit tests + e2e against the stub
# agent. No test is skipped. This is the single CI gate.
test: build
	go test ./...

# Static analysis (golangci-lint).
lint:
	golangci-lint run

# Everything CI runs.
check: lint test

clean:
	rm -f $(BINARY)
	go clean
