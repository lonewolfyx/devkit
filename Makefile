GO ?= go
ARCH := $(shell $(GO) env GOARCH)
APP ?= devkit
APPS := devkit portkit
devkit_NAME := DevKit
portkit_NAME := PortKit

ifeq ($(filter $(APP),$(APPS)),)
$(error APP must be devkit or portkit)
endif

NAME := $($(APP)_NAME)
DIR := packages/$(APP)
OUTPUT := $(DIR)/build
BUNDLE := $(OUTPUT)/darwin-$(ARCH)/$(NAME).app

.PHONY: build run dev test check live package

build package:
	$(MAKE) $@-app APP=devkit
	$(MAKE) $@-app APP=portkit

.PHONY: build-app package-app
build-app:
	$(GO) tool mygo build -platform darwin/$(ARCH) -skip-dmg $(DIR)

run: build-app
	open "$(BUNDLE)"

dev:
	$(GO) tool mygo dev $(DIR)

test:
	$(GO) test -count=1 ./...

check:
	$(GO) tool mygo native check packages/devkit/modules/desktop
	$(GO) tool mygo native check packages/portkit/modules/ports
	$(GO) vet ./...
	$(GO) test -race -count=1 ./...

live:
	DEVKIT_LIVE=1 $(GO) test -v -count=1 -parallel=6 ./packages/devkit/internal/devkit -run '^TestLiveDownloads$$'

package-app: build-app
	codesign --verify --strict --deep "$(BUNDLE)"
	ditto -c -k --keepParent "$(BUNDLE)" "$(OUTPUT)/$(NAME)-macOS-$(ARCH).zip"
