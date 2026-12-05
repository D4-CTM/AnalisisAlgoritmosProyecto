# Usage: make build <cmd|web>   ->  bin/<cmd|web>
#        make run <cmd|web> [ARGS="..."]
# Paths the programs write to (e.g. benchmark/) are relative to this directory.

APPS   := cmd web
TARGET := $(word 2,$(MAKECMDGOALS))

.PHONY: build run $(APPS) check-target

build: check-target
	go build -o bin/$(TARGET) ./src/$(TARGET)

run: check-target
	go run ./src/$(TARGET) $(ARGS)

check-target:
	@if [ -z "$(filter $(TARGET),$(APPS))" ]; then echo "Expected one of: $(APPS). e.g. make build cmd"; exit 1; fi

# Only names the app for build/run.
$(APPS):
	@:
