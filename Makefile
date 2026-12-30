ifndef VERSION
$(error Set a version with make release VERSION=2.1.1)
endif

RELEASE_DIR := dist/v$(VERSION)
ARCHIVE_PREFIX := $(RELEASE_DIR)/skytui_$(VERSION)
GO_BUILD := CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"

.PHONY: release
release:
	go test ./...

	mkdir -p "$(RELEASE_DIR)/darwin_arm64"
	GOOS=darwin GOARCH=arm64 $(GO_BUILD) -o "$(RELEASE_DIR)/darwin_arm64/skytui" .
	tar -C "$(RELEASE_DIR)/darwin_arm64" -czf "$(ARCHIVE_PREFIX)_darwin_arm64.tar.gz" skytui

	mkdir -p "$(RELEASE_DIR)/darwin_amd64"
	GOOS=darwin GOARCH=amd64 $(GO_BUILD) -o "$(RELEASE_DIR)/darwin_amd64/skytui" .
	tar -C "$(RELEASE_DIR)/darwin_amd64" -czf "$(ARCHIVE_PREFIX)_darwin_amd64.tar.gz" skytui

	mkdir -p "$(RELEASE_DIR)/linux_arm64"
	GOOS=linux GOARCH=arm64 $(GO_BUILD) -o "$(RELEASE_DIR)/linux_arm64/skytui" .
	tar -C "$(RELEASE_DIR)/linux_arm64" -czf "$(ARCHIVE_PREFIX)_linux_arm64.tar.gz" skytui

	mkdir -p "$(RELEASE_DIR)/linux_amd64"
	GOOS=linux GOARCH=amd64 $(GO_BUILD) -o "$(RELEASE_DIR)/linux_amd64/skytui" .
	tar -C "$(RELEASE_DIR)/linux_amd64" -czf "$(ARCHIVE_PREFIX)_linux_amd64.tar.gz" skytui

	mkdir -p "$(RELEASE_DIR)/windows_amd64"
	GOOS=windows GOARCH=amd64 $(GO_BUILD) -o "$(RELEASE_DIR)/windows_amd64/skytui.exe" .
	zip -q -j "$(ARCHIVE_PREFIX)_windows_amd64.zip" "$(RELEASE_DIR)/windows_amd64/skytui.exe"
