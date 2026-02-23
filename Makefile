ROOT_DIR := $(shell pwd)
BIN_DIR := $(ROOT_DIR)/bin
CONTROLLER_BIN := $(BIN_DIR)/stargrace-controller
SOCKET_PATH ?= /tmp/stargrace.sock
MODE ?= render
MESSAGE ?= Hello Stargrace

.PHONY: build-controller run-controller build-renderer run-renderer clean

build-controller:
	@mkdir -p "$(BIN_DIR)"
	go build -o "$(CONTROLLER_BIN)" ./controller/cmd/stargrace-controller

run-controller: build-controller
	"$(CONTROLLER_BIN)" --socket "$(SOCKET_PATH)" --mode "$(MODE)" --message "$(MESSAGE)"

build-renderer:
	swift build --package-path ./renderer

run-renderer: build-controller
	STARGRACE_SOCKET_PATH="$(SOCKET_PATH)" STARGRACE_CONTROLLER_PATH="$(CONTROLLER_BIN)" swift run --package-path ./renderer StargraceRenderer

clean:
	rm -rf "$(BIN_DIR)"
	rm -f "$(SOCKET_PATH)"
