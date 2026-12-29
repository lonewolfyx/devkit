GO ?= go
ARCH := $(shell $(GO) env GOARCH)
APP := build/darwin-$(ARCH)/DevKit.app

.PHONY: build run dev test check live package

build:
	$(GO) tool mygo build -platform darwin/$(ARCH) -skip-dmg

run: build
	open "$(APP)"

dev:
	$(GO) tool mygo dev

test:
	$(GO) test -count=1 ./...

check:
	$(GO) tool mygo native check modules/desktop
	$(GO) vet ./...
	$(GO) test -race -count=1 ./...

live:
	DEVKIT_LIVE=1 $(GO) test -v -count=1 ./internal/devkit -run '^TestLiveJetBrains$$'

package: build
	codesign --verify --strict --deep "$(APP)"
	ditto -c -k --keepParent "$(APP)" "build/DevKit-macOS-$(ARCH).zip"
