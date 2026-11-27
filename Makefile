export WAILS_EXP_USE_WAKE := 1

.PHONY: build dev run

build:
	wails3 build

dev:
	wails3 dev

run: build
	./bin/OpenDownload.exe
