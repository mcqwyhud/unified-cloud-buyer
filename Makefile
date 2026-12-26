BINARY := ust
INSTALL_DIR ?= $(CURDIR)

.PHONY: build test install uninstall

build:
	go build -o $(BINARY) ./cmd/ust

test:
	go test ./...

install:
	go build -trimpath -ldflags="-s -w" -o .ust-install ./cmd/ust
	mkdir -p "$(DESTDIR)$(INSTALL_DIR)"
	install -m 0755 .ust-install "$(DESTDIR)$(INSTALL_DIR)/$(BINARY)"
	rm -f .ust-install
	if [ -z "$(DESTDIR)" ] && [ "$(abspath $(INSTALL_DIR))" = "$(CURDIR)" ]; then :; else mkdir -p "$(DESTDIR)$(INSTALL_DIR)/config" && cp -Rn config/. "$(DESTDIR)$(INSTALL_DIR)/config/"; fi
	if [ ! -f "$(DESTDIR)$(INSTALL_DIR)/ust.yaml" ]; then cd "$(DESTDIR)$(INSTALL_DIR)" && ./ust init; fi

uninstall:
	rm -f "$(DESTDIR)$(INSTALL_DIR)/$(BINARY)"
