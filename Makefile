.DEFAULT_GOAL := help

GIT_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

BASE := $(shell cat VERSION 2>/dev/null || echo 0.0.0)
GIT_TAG := $(shell git describe --tags --exact-match 2>/dev/null)
EPOCH := $(shell date -u +%s)
BUILT_FROM := $(shell git status --porcelain 2>/dev/null | grep -q . && echo dirty || echo $(GIT_COMMIT))
VERSION ?= $(if $(GIT_TAG),$(GIT_TAG),$(BASE)-dev.$(EPOCH)_$(BUILT_FROM))

REPO ?= ygelfand/LANovo
RELEASES ?= https://github.com/$(REPO)/releases

BUILDVARS := github.com/ygelfand/LANovo/internal/layout
LDFLAGS := -X '$(BUILDVARS).Version=$(VERSION)' \
	-X '$(BUILDVARS).GitCommit=$(GIT_COMMIT)' \
	-X '$(BUILDVARS).BuildDate=$(BUILD_DATE)' \
	$(if $(COUNTERTOP_FILES_URL),-X 'github.com/ygelfand/libcountertop/pkg/network/releases.files=$(COUNTERTOP_FILES_URL)')

comma := ,
TAGS ?=
PACK ?=

BUILD_DIR := bin

UPX_VERSION := 5.3.0
UPX_DIR := $(BUILD_DIR)/upx-$(UPX_VERSION)
UPX := $(UPX_DIR)/build/upx
ASSET_DIR := internal/host/assets/payload

# lanovod targets the Lenovo Smart Display: APQ8053, Android Things 1.1 on Android 8.1 (API 27).
DEVICE_ARCH ?= arm
DEVICE_ENV := GOOS=linux GOARCH=$(DEVICE_ARCH) GOARM=7 CGO_ENABLED=0
DEVICE_LDFLAGS := -s -w $(LDFLAGS)
DEVICE_BIN := $(BUILD_DIR)/lanovod

ADB ?= adb
DEVICE_TMP := /data/local/tmp

DEVICE ?=
EXPECT_PLATFORM ?= msm8x53 msm8953 mt8167

ifneq ($(DEVICE),)
ADB := $(ADB) -s $(DEVICE)
SERIAL := --serial $(DEVICE)
endif

# init takes a service's SELinux domain from the label of the file it execs; /system/bin is system_file.
BOARD_SH = go run ./cmd/lanovo board --sh $(SERIAL)
STATE_DIR := /data/misc/lanovo

# The system block device carries a read-only flag a plain remount does not clear.
SETRW = blockdev --setrw $$(ls -d /dev/block/bootdevice/by-name /dev/block/platform/bootdevice/by-name 2>/dev/null | head -1)/system$$(getprop ro.boot.slot_suffix)

# A system-as-root board mounts the system image at /; a board with a standalone system partition mounts it at /system.
REMOUNT_MP = $$(grep -qE ' /system ' /proc/mounts && echo /system || echo /)

##@ Development

SDK_NDKS = $(lastword $(sort $(wildcard $(addsuffix /ndk/*,$(ANDROID_HOME) $(ANDROID_SDK_ROOT) $(HOME)/Android/Sdk))))
NDK ?= $(firstword $(ANDROID_NDK_HOME) $(ANDROID_NDK_LATEST_HOME) $(SDK_NDKS) $(wildcard /opt/homebrew/Caskroom/android-ndk/*/AndroidNDK*.app/Contents/NDK))
NDK_HOST := $(if $(filter Darwin,$(shell uname -s)),darwin-x86_64,linux-x86_64)
BOARD ?=
# lanovod carries the native helpers for every API a board names; BOARD=
# narrows the individual build-* targets below to one board's API.
NATIVE_APIS = $(shell go run ./cmd/native-target -all)
NATIVE_API = $(if $(BOARD),$(shell go run ./cmd/native-target $(BOARD)),$(firstword $(NATIVE_APIS)))
LIBCOUNTERTOP_MODULE := github.com/ygelfand/libcountertop
LIBCOUNTERTOP_DIR = $(shell go list -m -f '{{.Dir}}' $(LIBCOUNTERTOP_MODULE))
SURFACE_SRC = $(LIBCOUNTERTOP_DIR)/native/surface
SURFACE_BIN = $(BUILD_DIR)/lanovo-surface-api$(NATIVE_API)
SURFACE := /system/bin/lanovo-surface
CAMSHIM_BIN = $(BUILD_DIR)/liblanovo-camshim-api$(NATIVE_API).so
CAMERA_BIN = $(BUILD_DIR)/lanovo-camera-api$(NATIVE_API)
ASR_BIN = $(BUILD_DIR)/lanovo-asr-api$(NATIVE_API)
PRYON_BIN = $(BUILD_DIR)/lanovo-pryon-api$(NATIVE_API)
AIRPLAY_BIN = $(BUILD_DIR)/lanovo-airplay-api$(NATIVE_API)
COUNTERTOP_NATIVE = $(MAKE) -f "$(LIBCOUNTERTOP_DIR)/native/Makefile" API="$(NATIVE_API)" PREFIX=lanovo OUT="$(abspath $(BUILD_DIR))" NDK="$(NDK)" SURFACE_BIN="$(abspath $(SURFACE_BIN))" CAMERA_BIN="$(abspath $(CAMERA_BIN))" CAMSHIM_BIN="$(abspath $(CAMSHIM_BIN))" ASR_BIN="$(abspath $(ASR_BIN))" PRYON_BIN="$(abspath $(PRYON_BIN))" AIRPLAY_BIN="$(abspath $(AIRPLAY_BIN))"
PARTS_DIR := internal/parts/payload

# An Android 10 board runs the API-28 surface helper with this preloaded.
SHIM_API := 28
SHIM_SRC := internal/parts/shim/shim.c
SHIM := $(BUILD_DIR)/liblanovo-shim.so
SHIM_CC = $(NDK)/toolchains/llvm/prebuilt/$(NDK_HOST)/bin/armv7a-linux-androideabi$(SHIM_API)-clang

.PHONY: build
build: build-lanovo build-lanovod ## Build everything

.PHONY: build-lanovo
build-lanovo: ## Build the host CLI into ./bin
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/lanovo ./cmd/lanovo

.PHONY: build-native
build-native: build-shim ## Build the native helpers for every API a board names
	@for api in $(NATIVE_APIS); do \
		$(MAKE) --no-print-directory NATIVE_API=$$api \
			build-surface build-camshim build-camera build-asr build-pryon build-airplay || exit 1; \
	done

.PHONY: build-lanovod
build-lanovod: build-native ## Cross-compile lanovod for the displays, carrying their native parts (PACK=bin/upx-5.3.0/build/upx to compress it)
	@mkdir -p $(BUILD_DIR)
	rm -rf $(PARTS_DIR)
	@for api in $(NATIVE_APIS); do \
		d=$(PARTS_DIR)/api$$api; mkdir -p $$d && \
		cp $(BUILD_DIR)/lanovo-surface-api$$api $$d/lanovo-surface && \
		cp $(BUILD_DIR)/liblanovo-camshim-api$$api.so $$d/liblanovo-camshim.so && \
		cp $(BUILD_DIR)/lanovo-camera-api$$api $$d/lanovo-camera && \
		cp $(BUILD_DIR)/lanovo-asr-api$$api $$d/lanovo-asr && \
		cp $(BUILD_DIR)/lanovo-pryon-api$$api $$d/lanovo-pryon && \
		cp $(BUILD_DIR)/lanovo-airplay-api$$api $$d/lanovo-airplay || exit 1; \
	done
	cp $(SHIM) $(PARTS_DIR)/liblanovo-shim.so
	$(DEVICE_ENV) go build -tags "payload$(if $(TAGS),$(comma)$(TAGS))" -ldflags "$(DEVICE_LDFLAGS)" -o $(DEVICE_BIN) ./cmd/lanovod
	$(if $(PACK),$(PACK) -q $(DEVICE_BIN))
	$(if $(PACK),$(firstword $(PACK)) -q -t $(DEVICE_BIN))

.PHONY: upx
upx: $(UPX) ## Build the pinned UPX that packs device binaries

$(UPX):
	@command -v cmake >/dev/null || { echo "needs cmake: brew install cmake"; exit 1; }
	@mkdir -p $(UPX_DIR)
	curl -sSfL https://github.com/upx/upx/releases/download/v$(UPX_VERSION)/upx-$(UPX_VERSION)-src.tar.xz | tar -xJ -C $(UPX_DIR) --strip-components=1
	cmake -S $(UPX_DIR) -B $(UPX_DIR)/build -DCMAKE_BUILD_TYPE=Release >/dev/null
	cmake --build $(UPX_DIR)/build -j >/dev/null

# go list may know the version before its source archive has been downloaded.
.PHONY: countertop-native-source
countertop-native-source:
	@test -n "$(LIBCOUNTERTOP_DIR)" || go mod download $(LIBCOUNTERTOP_MODULE)

.PHONY: build-surface
build-surface: countertop-native-source ## Build the SurfaceFlinger helper with the NDK
	+$(COUNTERTOP_NATIVE) surface

.PHONY: build-camshim
build-camshim: countertop-native-source ## Build the camera service preload with the NDK
	+$(COUNTERTOP_NATIVE) camshim

.PHONY: build-camera
build-camera: countertop-native-source ## Build the camera helper with the NDK
	+$(COUNTERTOP_NATIVE) camera

.PHONY: build-asr
build-asr: countertop-native-source ## Build the speech recognizer helper with the NDK
	+$(COUNTERTOP_NATIVE) asr

.PHONY: build-pryon
build-pryon: countertop-native-source ## Build the Pryon wake word helper with the NDK
	+$(COUNTERTOP_NATIVE) pryon

.PHONY: build-airplay
build-airplay: countertop-native-source ## Build the AirPlay mirroring helper with the NDK
	+$(COUNTERTOP_NATIVE) airplay

$(SHIM): $(SHIM_SRC)
	@test -x "$(SHIM_CC)" || { echo "no NDK clang at $(SHIM_CC); set NDK or ANDROID_NDK_HOME"; exit 1; }
	@mkdir -p $(dir $@)
	$(SHIM_CC) -shared -fPIC -O2 -Wall -Wextra -o $@ $<

.PHONY: build-shim
build-shim: $(SHIM) ## Build the Android 10 preload for the API-28 surface helper

.PHONY: run-lanovo
run-lanovo: ## Run the host CLI (make run-lanovo ARGS="check")
	go run ./cmd/lanovo $(ARGS)

.PHONY: push-lanovod
push-lanovod: build-lanovod ## Push lanovod to /data/local/tmp for iteration
	@$(ADB) push $(DEVICE_BIN) $(DEVICE_TMP)/lanovod >/dev/null
	@$(ADB) shell chmod 755 $(DEVICE_TMP)/lanovod

TIMEOUT ?= 90s

PKG ?= ./...

.PHONY: test
test: ## Run tests (make test PKG=./internal/... TIMEOUT=30s)
	go test -timeout $(TIMEOUT) $(PKG)

HOST_CC ?= cc

.PHONY: test-native
test-native: countertop-native-source ## Run the shared native wire tests with the host compiler
	+$(COUNTERTOP_NATIVE) test HOST_CC="$(or $(HOST_CC),cc)"

.PHONY: test-race
test-race: ## Run tests with the race detector
	go test -race -timeout $(TIMEOUT) $(PKG)

.PHONY: fmt
fmt: ## Format Go source
	golangci-lint fmt

.PHONY: fmt-check
fmt-check: ## Fail when any Go source is unformatted
	golangci-lint fmt --diff

.PHONY: vet
vet: ## Run go vet
	go vet ./...
	$(DEVICE_ENV) go vet ./...

.PHONY: lint
lint: ## Run golangci-lint
	@if command -v golangci-lint >/dev/null; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, skipping"; \
	fi

.PHONY: tidy
tidy: ## Tidy go.mod / go.sum
	go mod tidy

COUNTERTOP ?= main

.PHONY: countertop
countertop: ## Point go.mod at a pushed libcountertop commit (COUNTERTOP=main, a branch, a commit or a tag)
	GOWORK=off go get $(LIBCOUNTERTOP_MODULE)@$(COUNTERTOP)
	GOWORK=off go mod tidy
	@GOWORK=off go list -m $(LIBCOUNTERTOP_MODULE)

.PHONY: check
check: fmt vet lint test ## Format, vet, lint and test

##@ Generate

.PHONY: thumbs
thumbs: device ## Render the visual picker's thumbnails on the device into what the binary embeds
	$(ADB) shell rm -rf /data/local/tmp/lanovo-thumbs
	$(ADB) shell lanovod ctl display thumbs /data/local/tmp/lanovo-thumbs
	rm -f $(CURDIR)/internal/ui/visual/thumbs/*.jpg
	$(ADB) pull /data/local/tmp/lanovo-thumbs/. $(CURDIR)/internal/ui/visual/thumbs/

MARK_SIZE ?= 1000x666!

.PHONY: logo
logo: ## Rescale the light and dark marks from assets/ into what the binary embeds
	magick assets/logo_light.png -resize $(MARK_SIZE) -colors 256 internal/brand/logo_light.png
	magick assets/logo_dark.png -resize $(MARK_SIZE) -colors 256 internal/brand/logo_dark.png


##@ Device (lanovod)

.PHONY: device
device: ## Say which device the device targets would write to, and refuse the wrong one
	@n=$$($(ADB) devices | grep -c "device$$"); \
	if [ "$$n" -eq 0 ]; then \
		echo "no device attached"; exit 1; \
	fi; \
	if [ "$$n" -gt 1 ] && [ -z "$(DEVICE)" ]; then \
		echo "$$n devices attached, so name one:"; \
		$(ADB) devices | grep "device$$" | sed 's/^/  make DEVICE=/;s/\tdevice$$//'; \
		exit 1; \
	fi; \
	platform=$$($(ADB) shell getprop ro.board.platform | tr -d '\r'); \
	model=$$($(ADB) shell getprop ro.product.model | tr -d '\r'); \
	if [ -n "$(EXPECT_PLATFORM)" ] && ! echo " $(EXPECT_PLATFORM) " | grep -q " $$platform "; then \
		echo "refusing: $$model is a $$platform, wanted one of: $(EXPECT_PLATFORM)"; \
		echo "these targets remount / and write to /system, so this is not a mistake to make twice"; \
		echo "override with EXPECT_PLATFORM= if that is wrong"; \
		exit 1; \
	fi; \
	echo "device: $$model ($$platform)"

.PHONY: payload
payload: ## Stage lanovod for embedding into the host CLI
	@$(MAKE) --no-print-directory build-lanovod
	@mkdir -p $(ASSET_DIR)
	cp $(DEVICE_BIN) $(ASSET_DIR)/lanovod
	@shasum -a 256 $(ASSET_DIR)/lanovod | awk '{print $$1}' > $(ASSET_DIR)/lanovod.sha256

.PHONY: dist
dist: payload ## Full build: lanovod, then the lanovo CLI carrying it
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -tags payload -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/lanovo ./cmd/lanovo

.PHONY: install-lanovod
install-lanovod: PACK = $(UPX) --lzma -2
install-lanovod: $(UPX) build-lanovod device ## Install lanovod, which puts its other parts in place as it starts
	@sh_vars=$$($(BOARD_SH)) || exit 1; eval "$$sh_vars"; \
		$(ADB) shell 'setprop ctl.stop lanovod; sleep 1'; \
		if [ "$$root" = /system ]; then \
			$(ADB) shell '$(SETRW) && mount -o remount,rw $(REMOUNT_MP)' && \
			$(ADB) push $(DEVICE_BIN) "$$binary" >/dev/null && \
			$(ADB) shell "chmod 755 $$binary; restorecon $$binary; sync" && \
			$(ADB) shell 'mount -o remount,ro $(REMOUNT_MP)' || exit 1; \
		else \
			$(ADB) shell "mkdir -p $${binary%/*}" && \
			$(ADB) push $(DEVICE_BIN) "$$binary" >/dev/null && \
			$(ADB) shell "chmod 755 $$binary; sync" || exit 1; \
		fi; \
		$(ADB) shell "ls -lZ $$binary"; \
		$(ADB) shell 'setprop ctl.start lanovod; sleep 1; echo "init.svc: lanovod $$(getprop init.svc.lanovod)"'

.PHONY: restart
restart: ## Restart lanovod through init
	@$(ADB) shell 'setprop ctl.stop lanovod; sleep 1; setprop ctl.start lanovod; \
		sleep 1; echo "init.svc: $$(getprop init.svc.lanovod)"'

.PHONY: state
state: ## Show what init says about lanovod
	@$(ADB) shell 'echo "init.svc: $$(getprop init.svc.lanovod)"; \
		echo "started:  $$(getprop ro.boottime.lanovod)"; \
		echo "selinux:  $$(getenforce)"; \
		echo "backlight: $$(cat /sys/class/leds/wled/brightness)"'

.PHONY: logs
logs: ## Tail lanovod logs from a connected display
	$(ADB) logcat -s lanovod:*

.PHONY: shell
shell: ## Open a root shell on a connected display
	$(ADB) shell

##@ Build & Release

AT ?= $(VERSION)
FROM ?= $(RELEASES)/download/$(AT)
PAGE ?= $(RELEASES)/tag/$(AT)

BOOT_TAG := boot-images
BOOT_DIR := assets/boot

.PHONY: boot-images
boot-images: ## Publish the recovery boot images the lanovo CLI fetches at install time (run once per board)
	@command -v gh >/dev/null || { echo "needs the gh CLI: brew install gh"; exit 1; }
	@go test ./internal/host/takeover/ -run TestBootImagesMatchTheCommittedFiles
	@gh release view $(BOOT_TAG) >/dev/null 2>&1 || \
		gh release create $(BOOT_TAG) --title "Boot images" \
			--notes "Per-board recovery boot images, fetched by the lanovo CLI at install time against a hash compiled into it."
	gh release upload $(BOOT_TAG) $(BOOT_DIR)/*.img --clobber
	@echo "$(BOOT_TAG) now serves the boot images"

.PHONY: manifest
manifest: build-lanovod ## Build lanovod and write the manifest a device fetches to find this build
	@$(MAKE) --no-print-directory manifest-json

.PHONY: manifest-json
manifest-json: ## Write the manifest for the lanovod already in bin
	go run ./cmd/mkmanifest \
		-version "$(AT)" \
		-from "$(FROM)" \
		-arm $(DEVICE_BIN) \
		-title "LANovo $(AT)" \
		-release-url "$(PAGE)" \
		-out $(BUILD_DIR)/manifest.json
	@cat $(BUILD_DIR)/manifest.json

NEXT_DEV := $(BASE)-dev.$(EPOCH)

.PHONY: release-dev
release-dev: ## Tag this commit as the next dev prerelease; the release workflow builds it
	@$(MAKE) --no-print-directory tag TAG=$(NEXT_DEV)

.PHONY: release-dev-local
release-dev-local: $(UPX) ## Build this working tree here and publish it as the next dev prerelease
	@command -v gh >/dev/null || { echo "needs the gh CLI: brew install gh"; exit 1; }
	@command -v goreleaser >/dev/null || { echo "needs goreleaser: brew install goreleaser"; exit 1; }
	@$(MAKE) --no-print-directory publish-local TAG=$(NEXT_DEV)_local

.PHONY: publish-local
publish-local:
	VERSION=$(TAG) PACK="$(UPX) --lzma -2" goreleaser release --snapshot --clean
	@for f in dist/host_*/lanovo dist/host_*/lanovo.exe; do \
		[ -f "$$f" ] || continue; \
		d=$$(basename $$(dirname $$f)); \
		os=$$(echo $$d | cut -d_ -f2); \
		arch=$$(echo $$d | cut -d_ -f3); \
		if [ "$$arch" = amd64 ]; then arch=x86_64; fi; \
		ext=$${f##*.}; [ "$$ext" = exe ] && ext=.exe || ext=; \
		cp "$$f" "dist/lanovo_$${os}_$${arch}$${ext}"; \
	done
	@$(MAKE) --no-print-directory manifest-json VERSION=$(TAG) FROM=$(RELEASES)/download/$(TAG) PAGE=$(RELEASES)/tag/$(TAG)
	gh release create $(TAG) --prerelease --title $(TAG) \
		--notes "Built locally from $(BUILT_FROM), not by CI." \
		dist/lanovo_* $(DEVICE_BIN) $(BUILD_DIR)/manifest.json
	@echo "dev channel now serves $(TAG)"

.PHONY: release
release: ## Release the version in VERSION, then start the next patch version
	@git diff --quiet HEAD -- VERSION || { echo "VERSION has local changes"; exit 1; }
	git push origin HEAD
	@$(MAKE) --no-print-directory tag TAG=$(BASE)
	@next=$$(echo $(BASE) | awk -F. -v OFS=. '{$$NF += 1; print}'); \
		echo "$$next" > VERSION; \
		git commit -q -m "Start $$next" VERSION; \
		echo "VERSION is now $$next (committed, not pushed)"

.PHONY: tag
tag:
	@test -n "$(TAG)" || { echo "usage: make release, make release-dev, make release-dev-local, or make tag TAG=0.0.2"; exit 1; }
	@git fetch -q origin && git branch -r --contains HEAD | grep -q . || { echo "push HEAD first"; exit 1; }
	@git rev-parse -q --verify "refs/tags/$(TAG)" >/dev/null && { echo "$(TAG) already exists"; exit 1; } || true
	git tag -a "$(TAG)" -m "LANovo $(TAG)"
	git push origin "$(TAG)"
	@echo "pushed $(TAG) — the release workflow builds it from here"

.PHONY: snapshot
snapshot: ## Build a local goreleaser snapshot
	goreleaser release --snapshot --clean

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf $(BUILD_DIR) dist/ coverage.out
	rm -rf $(ASSET_DIR)
	go clean

##@ Help

.PHONY: help
help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)
