.PHONY: build test clean

ifeq ($(OS),Windows_NT)
BIN := bin/lunar-adblock.exe
MKDIR := if not exist bin mkdir bin
else
# Cross-compile Windows binary from Unix hosts.
BIN := bin/lunar-adblock.exe
MKDIR := mkdir -p bin
export GOOS := windows
export GOARCH := amd64
endif

build:
	@$(MKDIR)
	go build -ldflags="-s -w" -o $(BIN) ./cmd/lunar-adblock

test:
	go test ./...

clean:
	go clean
	rm -f bin/lunar-adblock.exe 2>/dev/null || del /q bin\lunar-adblock.exe 2>nul || true
