GO ?= go
BIN ?= bin/gorify
GOBIN ?= $(shell $(GO) env GOPATH)/bin

.PHONY: build test lint install clean

build:
	$(GO) build -o $(BIN) ./cmd/gorify

test:
	$(GO) test ./...

lint: build
	./$(BIN) .

install: build
	install -d $(GOBIN)
	install -m 0755 $(BIN) $(GOBIN)/gorify

clean:
	rm -rf bin
