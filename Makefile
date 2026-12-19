.PHONY: build run test clean install

BINARY := serwer
DATA_DIR ?= ./data
BACKUP_DIR ?= ./backups

build:
	go fmt ./...
	go build -trimpath -ldflags="-s -w" -o $(BINARY) .

windows:
	mkdir -p dist
	test -n "$(TRUSTED_RELEASE_PUBLIC_KEY)" || (echo "Set TRUSTED_RELEASE_PUBLIC_KEY to the 64-character Ed25519 public key hex." >&2; exit 1)
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/Serwer32GB.exe .
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.trustedReleasePublicKey=$(TRUSTED_RELEASE_PUBLIC_KEY)" -o dist/ReleaseTool.exe ./cmd/release-tool

run: build
	SERVER_ADDR=127.0.0.1:8080 SERVER_DATA_DIR=$(DATA_DIR) SERVER_BACKUP_DIR=$(BACKUP_DIR) ./$(BINARY)

test:
	go test ./...

install: build
	./scripts/install.sh

clean:
	rm -f $(BINARY)
