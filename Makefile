BINARY := collect-windows.exe
GOOS   := windows
GOARCH := amd64
ICON_PNG  := icon.png
ICON_ICO  := icon.ico
SYSO      := rsrc_windows_amd64.syso
ICO_SIZES := 256,128,64,48,32,24,16

.PHONY: build gui clean tidy icon

build: $(SYSO)
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BINARY) .

gui: $(SYSO)
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -ldflags "-H=windowsgui -s -w" -o $(BINARY) .

icon: $(SYSO)

$(SYSO): $(ICON_ICO)
	rsrc -ico $(ICON_ICO) -arch $(GOARCH) -o $(SYSO)

$(ICON_ICO): $(ICON_PNG)
	magick $(ICON_PNG) -define icon:auto-resize=$(ICO_SIZES) $(ICON_ICO)

tidy:
	GOOS=$(GOOS) GOARCH=$(GOARCH) go mod tidy

clean:
	rm -f $(BINARY) $(ICON_ICO) $(SYSO)
