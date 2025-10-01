.PHONY: all test build clean enable

DRIVER_IMAGE ?= "d1ag/otel-log-driver"
PLUGIN_TAG := $(shell ./scripts/tag.sh)
PLUGIN_ARCH ?=

all: docker-driver

docker-driver: clean
	@echo "--> Building rootfs"
	mkdir -p ./_build/rootfs
	docker build -t rootfsimage -f ./dockerfile .
	@echo "--> Extracting rootfs"
	ID=$$(docker create rootfsimage true) && (docker export $$ID | tar -x -C ./_build/rootfs) && docker rm -vf $$ID
	docker rmi rootfsimage -f
	@echo "--> Building plugin $(DRIVER_IMAGE):$(PLUGIN_TAG)$(PLUGIN_ARCH)"
	docker plugin create $(DRIVER_IMAGE):$(PLUGIN_TAG)$(PLUGIN_ARCH) .
	docker plugin create $(DRIVER_IMAGE):latest$(PLUGIN_ARCH) .

push:
	docker plugin push $(DRIVER_IMAGE):$(PLUGIN_TAG)$(PLUGIN_ARCH)
	docker plugin push $(DRIVER_IMAGE):latest$(PLUGIN_ARCH)

enable:
	docker plugin enable $(DRIVER_IMAGE):$(PLUGIN_TAG)$(PLUGIN_ARCH)

clean:
	-docker plugin disable $(DRIVER_IMAGE):$(PLUGIN_TAG)$(PLUGIN_ARCH)
	-docker plugin rm $(DRIVER_IMAGE):$(PLUGIN_TAG)$(PLUGIN_ARCH)
	-docker plugin rm $(DRIVER_IMAGE):latest$(PLUGIN_ARCH)
	rm -rf ./_build/rootfs

test:
	@if command -v grc > /dev/null; then \
		grc go test ./driver ; \
	else \
		go test ./driver ; \
	fi
