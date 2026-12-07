.PHONY: all clean desktop macos icons

# Output directories
BUILD_DIR := build
ICONSET_DIR := $(BUILD_DIR)/icon.iconset
APP_NAME := emmd
APP_BUNDLE := $(BUILD_DIR)/$(APP_NAME).app

# Source files
ICON_MASTER := cmd/desktop/icon.webp
ICON_ICNS := $(BUILD_DIR)/icon.icns
ICON_GRID := $(BUILD_DIR)/icon_grid.png
IOS_ICON := ios/Sources/Resources/Assets.xcassets/AppIcon.appiconset/icon.png

# Version stamped into the binary with -ldflags. Supplied on the command line
# (make ... VERSION=...). When empty (a plain local build or a source tarball)
# no version is injected and the binary resolves its version at runtime from
# the archive substitution.
VERSION ?=
ifneq ($(VERSION),)
VERSION_LDFLAGS := -X github.com/user-none/emmd.Version=$(VERSION)
endif

# Build all targets
all: desktop

# Build the desktop binary
desktop:
	go build -ldflags "$(VERSION_LDFLAGS)" -o $(BUILD_DIR)/emmd ./cmd/desktop/

# Build macOS .app bundle
macos: desktop icons
	@echo "Creating $(APP_NAME).app bundle..."
	@mkdir -p "$(APP_BUNDLE)/Contents/MacOS"
	@mkdir -p "$(APP_BUNDLE)/Contents/Resources"
	@cp $(BUILD_DIR)/emmd "$(APP_BUNDLE)/Contents/MacOS/"
	@cp $(ICON_ICNS) "$(APP_BUNDLE)/Contents/Resources/icon.icns"
	@cp assets/macos_info.plist "$(APP_BUNDLE)/Contents/Info.plist"
	@echo "APPL????" > "$(APP_BUNDLE)/Contents/PkgInfo"
	@echo "Signing app bundle..."
	@codesign --force --sign - --deep "$(APP_BUNDLE)"
	@echo "Created $(APP_BUNDLE)"

# Generate icons from the master image.
icons: $(ICON_ICNS) $(IOS_ICON)

# iOS icon: the 1024x1024 master converted to PNG.
$(IOS_ICON): $(ICON_MASTER)
	@echo "Generating iOS icon..."
	@sips -s format png $(ICON_MASTER) --out $(IOS_ICON)

# The master fills its canvas edge to edge. macOS lays app icons on a grid
# whose artwork occupies the centered 824 x 824 of a 1024 canvas with
# transparent margins, so the sizes are generated from a padded copy; an
# icon off the grid is scaled down and shown on a backing plate.
$(ICON_ICNS): $(ICON_MASTER) | $(BUILD_DIR)
	@echo "Generating macOS icon..."
	@mkdir -p $(ICONSET_DIR)
	@sips -s format png -z 824 824 $(ICON_MASTER) --out $(ICON_GRID)
	@sips -s format png -p 1024 1024 $(ICON_GRID) --out $(ICON_GRID)
	@sips -s format png -z 16 16 $(ICON_GRID) --out $(ICONSET_DIR)/icon_16x16.png
	@sips -s format png -z 32 32 $(ICON_GRID) --out $(ICONSET_DIR)/icon_16x16@2x.png
	@sips -s format png -z 32 32 $(ICON_GRID) --out $(ICONSET_DIR)/icon_32x32.png
	@sips -s format png -z 64 64 $(ICON_GRID) --out $(ICONSET_DIR)/icon_32x32@2x.png
	@sips -s format png -z 128 128 $(ICON_GRID) --out $(ICONSET_DIR)/icon_128x128.png
	@sips -s format png -z 256 256 $(ICON_GRID) --out $(ICONSET_DIR)/icon_128x128@2x.png
	@sips -s format png -z 256 256 $(ICON_GRID) --out $(ICONSET_DIR)/icon_256x256.png
	@sips -s format png -z 512 512 $(ICON_GRID) --out $(ICONSET_DIR)/icon_256x256@2x.png
	@sips -s format png -z 512 512 $(ICON_GRID) --out $(ICONSET_DIR)/icon_512x512.png
	@sips -s format png -z 1024 1024 $(ICON_GRID) --out $(ICONSET_DIR)/icon_512x512@2x.png
	@iconutil -c icns $(ICONSET_DIR) -o $(ICON_ICNS)
	@rm -rf $(ICONSET_DIR) $(ICON_GRID)
	@echo "Created $(ICON_ICNS)"

$(BUILD_DIR):
	@mkdir -p $(BUILD_DIR)

clean:
	rm -rf $(BUILD_DIR)
