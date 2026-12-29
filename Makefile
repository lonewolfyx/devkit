GO ?= go
ARCH := $(shell $(GO) env GOARCH)
APP ?= devkit
APPS := devkit port
devkit_NAME := DevKit
port_NAME := Port

ifeq ($(filter $(APP),$(APPS)),)
$(error APP must be devkit or port)
endif

NAME := $($(APP)_NAME)
DIR := packages/$(APP)
OUTPUT := $(DIR)/build
BUNDLE := $(OUTPUT)/darwin-$(ARCH)/$(NAME).app

.PHONY: build run dev test check live package

build package:
	$(MAKE) $@-app APP=devkit
	$(MAKE) $@-app APP=port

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
	$(GO) tool mygo native check packages/port/modules/ports
	$(GO) vet ./...
	$(GO) test -race -count=1 ./...

live:
	DEVKIT_LIVE=1 $(GO) test -v -count=1 ./packages/devkit/internal/devkit -run '^TestLiveJetBrains$$'

package-app: build-app
	codesign --verify --strict --deep "$(BUNDLE)"
	ditto -c -k --keepParent "$(BUNDLE)" "$(OUTPUT)/$(NAME)-macOS-$(ARCH).zip"
