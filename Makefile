BINARY := collect-windows.exe
GOOS   := windows
GOARCH := amd64

.PHONY: build gui clean tidy

build:
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BINARY) .

gui:
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags "-H=windowsgui -s -w" -o $(BINARY) .

tidy:
	GOOS=$(GOOS) GOARCH=$(GOARCH) go mod tidy

clean:
	rm -f $(BINARY)
