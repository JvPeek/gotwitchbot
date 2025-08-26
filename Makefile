.PHONY: all win linux clean

# Output executable names
LINUX_OUT = twitch_bot
WINDOWS_OUT = twitch_bot.exe

all: linux win

linux:
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o $(LINUX_OUT) .
	@echo "Linux build complete: $(LINUX_OUT)"

win:
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o $(WINDOWS_OUT) .
	@echo "Windows build complete: $(WINDOWS_OUT)"

clean:
	@echo "Cleaning up build artifacts..."
	rm -f $(LINUX_OUT) $(WINDOWS_OUT)
	@echo "Clean complete."

# Helper targets (run these manually if needed)
mod_init:
	@echo "Initializing Go module..."
	go mod init chrisbot
	@echo "Go module initialized."

mod_tidy:
	@echo "Tidying Go module dependencies..."
	go mod tidy
	@echo "Go module dependencies tidied."
