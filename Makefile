.PHONY: build test clean

BIN := bin/lunar-adblock.exe

ifeq ($(OS),Windows_NT)
GOENV :=
MKDIR := if not exist bin mkdir bin
CLEAN_BIN := powershell -NoProfile -Command "if (Test-Path '$(BIN)') { Remove-Item -Force '$(BIN)' }"
else
# Cross-compile the release binary from Unix-like hosts.
GOENV := GOOS=windows GOARCH=amd64 CGO_ENABLED=0
MKDIR := mkdir -p bin
CLEAN_BIN := rm -f $(BIN)
endif

build:
	@$(MKDIR)
	$(GOENV) go build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/lunar-adblock

test:
	go test ./...

vet:
	go vet ./...

clean:
	go clean
	@$(CLEAN_BIN)
