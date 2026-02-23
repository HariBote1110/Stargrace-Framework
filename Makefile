ROOT_DIR := $(shell pwd)
BIN_DIR := $(ROOT_DIR)/bin
CONTROLLER_BIN := $(BIN_DIR)/stargrace-controller
DEV_SCRIPT := $(ROOT_DIR)/scripts/dev.sh
SOCKET_PATH ?= /tmp/stargrace.sock
EVENT_SOCKET_PATH ?= /tmp/stargrace-events.sock
MODE ?= counter
MESSAGE ?= Stargrace Counter

.PHONY: build-controller run-controller build-renderer run-renderer dev dev-text clean

build-controller:
	@mkdir -p "$(BIN_DIR)"
	go build -o "$(CONTROLLER_BIN)" ./controller/cmd/stargrace-controller

run-controller: build-controller
	"$(CONTROLLER_BIN)" --socket "$(SOCKET_PATH)" --event-socket "$(EVENT_SOCKET_PATH)" --mode "$(MODE)" --message "$(MESSAGE)"

build-renderer:
	swift build --package-path ./renderer

dev:
	"$(DEV_SCRIPT)" --socket "$(SOCKET_PATH)" --event-socket "$(EVENT_SOCKET_PATH)" --mode "$(MODE)" --message "$(MESSAGE)"

dev-text:
	"$(DEV_SCRIPT)" --socket "$(SOCKET_PATH)" --event-socket "$(EVENT_SOCKET_PATH)" --mode "text" --message "$(MESSAGE)"

run-renderer: dev

clean:
	rm -rf "$(BIN_DIR)"
	rm -f "$(SOCKET_PATH)"
	rm -f "$(EVENT_SOCKET_PATH)"
