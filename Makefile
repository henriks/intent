BINARY  := intent
MODULE  := github.com/hsaksela/intent
GOFLAGS ?=

.PHONY: all build install test vet lint fmt clean tui validate-testdata

all: vet test build

build:
	go build $(GOFLAGS) -o $(BINARY) .

install:
	go install $(GOFLAGS) .

test:
	go test ./...

test-fresh:
	go test -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

lint:
	@command -v staticcheck >/dev/null 2>&1 || { echo "staticcheck not installed: go install honnef.co/go/tools/cmd/staticcheck@latest"; exit 1; }
	staticcheck ./...

clean:
	rm -f $(BINARY)
	go clean ./...

tui: build
	./$(BINARY) tui

validate-testdata: build
	./$(BINARY) validate --root ./testdata/valid_repo
	./$(BINARY) validate --root ./testdata/invalid_repo || true
