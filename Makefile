APP := Retail Sales Import.app

.PHONY: all windows macos test

all: windows macos

windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags=-H=windowsgui -o dist/retail-sales-windows-amd64.exe .

macos:
	@set -e; for arch in arm64 amd64; do \
		dir="dist/macos-$$arch"; \
		bundle="$$dir/$(APP)/Contents"; \
		mkdir -p "$$bundle/MacOS"; \
		cp packaging/Info.plist "$$bundle/Info.plist"; \
		CGO_ENABLED=0 GOOS=darwin GOARCH=$$arch go build -o "$$bundle/MacOS/retail-sales" .; \
		tar -czf "dist/retail-sales-macos-$$arch.tar.gz" -C "$$dir" "$(APP)"; \
	done

test:
	go test ./...
