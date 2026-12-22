BINARY := buyer
PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
DATADIR ?= $(PREFIX)/share/unified-cloud-buyer

.PHONY: build test install uninstall

build:
	go build -o $(BINARY) ./cmd/buyer

test:
	go test ./...

install:
	go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/buyer
	install -d "$(DESTDIR)$(BINDIR)" "$(DESTDIR)$(DATADIR)/config"
	install -m 0755 "$(BINARY)" "$(DESTDIR)$(BINDIR)/$(BINARY)"
	cp -Rn config/. "$(DESTDIR)$(DATADIR)/config/"
	rm -f "$(BINARY)"

uninstall:
	rm -f "$(DESTDIR)$(BINDIR)/$(BINARY)"
