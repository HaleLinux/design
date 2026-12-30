# hale-design, the ready designs and what they need in KDE. See README.md.
GO      ?= go
PREFIX  ?= /usr
DESTDIR ?=
usr     := $(DESTDIR)$(PREFIX)

.PHONY: build check install looks

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "-s -w" -o build/hale-design ./cmd/hale-design

# One test goes from every design to every other one, and each file on these ways has to reach the disk. On a slow disk
# that takes longer than the ten minutes that go gives.
check: build
	@test -z "$$(gofmt -l cmd internal tests)" || { gofmt -l cmd internal tests; echo "run gofmt"; exit 1; }
	$(GO) vet ./...
	$(GO) test -timeout 30m ./...

# The finished looks of the styles, which other repositories copy. A test says when they are old.
looks: build
	rm -rf build/share && mkdir -p build/share/hale && cp -r styles build/share/hale/
	for s in tan ada pano; do XDG_DATA_DIRS=$(CURDIR)/build/share build/hale-design style $$s > looks/$$s.json || exit 1; done

install:
	install -D -m 755 -t $(usr)/bin build/hale-design
	install -D -m 644 -t $(usr)/share/hale/designs designs/*.json
	install -D -m 644 -t $(usr)/share/hale/styles styles/*.json
	install -D -m 644 -t $(DESTDIR)/etc/skel/.config/hale skel/design.json
	install -D -m 644 -t $(usr)/lib/systemd/user systemd/hale-design.service
	install -d $(usr)/share/kwin/scripts
	cp -r --no-preserve=ownership kwin/hale-gaps $(usr)/share/kwin/scripts/
