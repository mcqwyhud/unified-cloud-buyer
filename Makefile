BINARY := ust
INSTALL_DIR ?= .

.PHONY: build test install uninstall

build:
	go build -o $(BINARY) ./cmd/ust

test:
	go test ./...

install:
	go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/ust
	mkdir -p "$(DESTDIR)$(INSTALL_DIR)/config"
	install -m 0755 "$(BINARY)" "$(DESTDIR)$(INSTALL_DIR)/$(BINARY)"
	cp -Rn config/. "$(DESTDIR)$(INSTALL_DIR)/config/"
	if [ ! -f "$(DESTDIR)$(INSTALL_DIR)/ust.yaml" ]; then cp ust.example.yaml "$(DESTDIR)$(INSTALL_DIR)/ust.yaml"; chmod 600 "$(DESTDIR)$(INSTALL_DIR)/ust.yaml"; fi
	rm -f "$(BINARY)"

uninstall:
	rm -f "$(DESTDIR)$(INSTALL_DIR)/$(BINARY)"
