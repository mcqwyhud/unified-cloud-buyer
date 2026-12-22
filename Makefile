BINARY := ust
PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
DATADIR ?= $(PREFIX)/share/unified-service-tool

.PHONY: build test install uninstall

build:
	go build -o $(BINARY) ./cmd/ust

test:
	go test ./...

install:
	go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/ust
	install -d "$(DESTDIR)$(BINDIR)" "$(DESTDIR)$(DATADIR)/config"
	install -m 0755 "$(BINARY)" "$(DESTDIR)$(BINDIR)/$(BINARY)"
	cp -Rn config/. "$(DESTDIR)$(DATADIR)/config/"
	rm -f "$(BINARY)"

uninstall:
	rm -f "$(DESTDIR)$(BINDIR)/$(BINARY)"
