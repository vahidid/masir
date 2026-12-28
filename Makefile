TAGS := with_gvisor,with_openvpn,with_openconnect
APP := dist/Masir.app
export MACOSX_DEPLOYMENT_TARGET := 13.0
export CGO_LDFLAGS := -mmacosx-version-min=13.0

.PHONY: app frontend run test dev icon clean

app: frontend build/icon.icns
	rm -rf $(APP)
	mkdir -p $(APP)/Contents/MacOS $(APP)/Contents/Resources
	go build -tags production -trimpath -ldflags "-s -w" -o $(APP)/Contents/MacOS/Masir .
	go build -tags $(TAGS) -trimpath -ldflags "-s -w" -o $(APP)/Contents/MacOS/masird ./cmd/masird
	cp build/Info.plist $(APP)/Contents/Info.plist
	cp build/icon.icns $(APP)/Contents/Resources/icon.icns
# macOS 27 shows the owner of a connection only to programs with a dotted name.
	codesign --force --sign - --identifier app.masir.service $(APP)/Contents/MacOS/masird
	codesign --force --sign - $(APP)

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

test:
	go vet -tags $(TAGS) ./internal/... ./cmd/...
	go test -tags $(TAGS) ./internal/... ./lists
	cd frontend && npx tsc --noEmit && node --experimental-strip-types --no-warnings --test "test/*.mjs"

# A test service without administrator rights, and the interface in a browser
# at http://127.0.0.1:29880. Its traffic comes in through the proxy 127.0.0.1:29874.
dev: frontend
	go build -tags $(TAGS) -o .dev/masird ./cmd/masird
	.dev/masird -folder .dev/data -socket .dev/masir.sock -proxy 29874 & \
	trap "kill $$!" EXIT; go run ./tools/devserver -socket .dev/masir.sock

clean:
	rm -rf dist .dev frontend/dist
