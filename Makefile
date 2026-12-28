TAGS := with_gvisor,with_openvpn,with_openconnect
APP := dist/Masir.app
VERSION := $(shell sed -n 's/^const Version = "\(.*\)"/\1/p' internal/model/model.go)
export MACOSX_DEPLOYMENT_TARGET := 13.0
export CGO_LDFLAGS := -mmacosx-version-min=13.0

.PHONY: app release version frontend run test dev clean

app: frontend build/icon.icns
	rm -rf $(APP)
	mkdir -p $(APP)/Contents/MacOS $(APP)/Contents/Resources
	go build -tags production -trimpath -ldflags "-s -w" -o $(APP)/Contents/MacOS/Masir .
	go build -tags $(TAGS) -trimpath -ldflags "-s -w" -o $(APP)/Contents/MacOS/masird ./cmd/masird
	cd netbird && go build -trimpath -ldflags "-s -w" -o ../$(APP)/Contents/MacOS/app.masir.netbird .
	cp build/Info.plist $(APP)/Contents/Info.plist
	plutil -replace CFBundleShortVersionString -string $(VERSION) $(APP)/Contents/Info.plist
	plutil -replace CFBundleVersion -string $(VERSION) $(APP)/Contents/Info.plist
	cp build/icon.icns $(APP)/Contents/Resources/icon.icns
# macOS 27 shows the owner of a connection only to programs with a dotted name.
	codesign --force --sign - --identifier app.masir.service $(APP)/Contents/MacOS/masird
	codesign --force --sign - --identifier app.masir.netbird $(APP)/Contents/MacOS/app.masir.netbird
	codesign --force --sign - $(APP)

# The files of a release on GitHub, for Apple silicon and for Intel. The updater
# in the app finds its file by "darwin" and the processor in the name.
release:
	rm -rf dist/release && mkdir -p dist/release
	for arch in arm64 amd64; do \
	  GOARCH=$$arch CGO_ENABLED=1 $(MAKE) app APP=dist/$$arch/Masir.app && \
	  codesign --verify --deep --strict dist/$$arch/Masir.app && \
	  ditto -c -k --norsrc --keepParent dist/$$arch/Masir.app dist/release/Masir-$(VERSION)-darwin-$$arch.zip || exit 1; \
	done
	cd dist/release && shasum -a 256 *.zip > SHA256SUMS

version:
	@echo $(VERSION)

frontend: frontend/node_modules
	cd frontend && npm run build

frontend/node_modules: frontend/package-lock.json
	cd frontend && npm ci
	touch $@

build/icon.icns: build/icon-1024.png
	rm -rf build/icon.iconset && mkdir build/icon.iconset
	for s in 16 32 128 256 512; do \
	  sips -z $$s $$s $< --out build/icon.iconset/icon_$${s}x$${s}.png >/dev/null; \
	  sips -z $$((s*2)) $$((s*2)) $< --out build/icon.iconset/icon_$${s}x$${s}@2x.png >/dev/null; \
	done
	iconutil -c icns build/icon.iconset -o $@ && rm -r build/icon.iconset

run: app
	open $(APP)

test: frontend/node_modules
	go vet -tags $(TAGS) ./internal/... ./cmd/...
	go test -tags $(TAGS) ./internal/... ./lists
	cd netbird && go vet . && go test .
	cd frontend && npx tsc --noEmit && node --experimental-strip-types --no-warnings --test "test/*.mjs"

# A test service without administrator rights, and the interface in a browser
# at http://127.0.0.1:29880. Its traffic comes in through the proxy 127.0.0.1:29874.
dev: frontend
	go build -tags $(TAGS) -o .dev/masird ./cmd/masird
	cd netbird && go build -o ../.dev/app.masir.netbird .
	.dev/masird -folder .dev/data -socket .dev/masir.sock -proxy 29874 & \
	trap "kill $$!" EXIT; go run ./tools/devserver -socket .dev/masir.sock

clean:
	rm -rf dist .dev frontend/dist
