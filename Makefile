APP_NAME := NBTEditor
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
PLATFORM := darwin/arm64

GOBIN := $(or $(shell go env GOBIN 2>/dev/null),$(shell go env GOPATH 2>/dev/null)/bin)
WAILS := $(GOBIN)/wails

APP_BUNDLE := build/bin/$(APP_NAME).app
DIST_ZIP   := dist/$(APP_NAME)-$(VERSION)-macos-arm64.zip
SIGN_TMP   := $(or $(TMPDIR),/tmp/)$(APP_NAME)-sign

.DEFAULT_GOAL := help
.PHONY: help precheck setup dev test build dist icon clean check-wails

help: ## List the commands
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*## "}; {printf "  make %-9s %s\n", $$1, $$2}'

precheck: ## Check system requirements (macOS, Xcode tools, Homebrew, Go)
	@./scripts/precheck.sh

setup: ## Install project dependencies (Wails CLI, Go packages)
	@./scripts/setup.sh

dev: check-wails ## Run the app with live reload
	$(WAILS) dev

test: ## Run the Go tests
	go test ./...

build: check-wails ## Build the .app into build/bin/
	$(WAILS) build -clean -platform $(PLATFORM)
	@# Ad-hoc sign the whole bundle so macOS offers "Open Anyway" instead of
	@# calling a downloaded copy "damaged". No Apple developer account needed.
	@# codesign rejects extended attributes macOS may have added, so sign a
	@# clean copy and move it back.
	rm -rf $(SIGN_TMP) && mkdir -p $(SIGN_TMP)
	ditto --norsrc --noextattr --noacl $(APP_BUNDLE) $(SIGN_TMP)/$(APP_NAME).app
	codesign --force --deep --sign - $(SIGN_TMP)/$(APP_NAME).app
	rm -rf $(APP_BUNDLE) && ditto $(SIGN_TMP)/$(APP_NAME).app $(APP_BUNDLE) && rm -rf $(SIGN_TMP)
	codesign --verify --deep --strict $(APP_BUNDLE)

dist: build ## Build and zip the .app into dist/ for GitHub Releases
	@mkdir -p dist
	@rm -f $(DIST_ZIP)
	@# Leave out extended attributes (iCloud Drive adds some to synced folders)
	@# so they can't break the signature in the zip.
	ditto -c -k --norsrc --noextattr --noacl --keepParent $(APP_BUNDLE) $(DIST_ZIP)
	@echo "Created $(DIST_ZIP)"

icon: ## Redraw build/appicon.png (and the in-app copy) from tools/icongen
	cd tools/icongen && go run . -o ../../build/appicon.png
	sips -Z 256 build/appicon.png --out frontend/src/icon.png >/dev/null
	rm -f build/darwin/iconfile.icns

clean: ## Remove build output
	rm -rf build/bin dist

check-wails:
	@test -x $(WAILS) || { echo "Wails CLI not found at $(WAILS). Run: make setup"; exit 1; }
