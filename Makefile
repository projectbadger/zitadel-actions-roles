VERSION = $(shell git describe --tags --always --dirty)
LDFLAGS=-X main.version=$(VERSION) -s -w
OSARCH=$(shell go env GOHOSTOS)-$(shell go env GOHOSTARCH)
GOAUTODOC_CMD = $(GOPATH)/bin/autodoc
ECHO = "/usr/bin/echo"
GOAUTODOC_CMD = $(shell go env GOPATH)/bin/autodoc
GOAUTODOC_PKG = "github.com/projectbadger/autodoc"

GOPHERSERVER=\
	zitadel-actions-roles-darwin-arm64 \
	zitadel-actions-roles-darwin-amd64 \
	zitadel-actions-roles-linux-amd64 \
	zitadel-actions-roles-linux-arm64 \
	zitadel-actions-roles-linux-arm

install-autodoc:
	go install $(GOAUTODOC_PKG)@latest

install-gotext:
	go install golang.org/x/text/cmd/gotext@latest

install-dependencies: install-autodoc install-gotext

build-docs:
	$(GOAUTODOC_CMD) -package ./pkg/config > ./pkg/config/README.md
	$(GOAUTODOC_CMD) -package ./pkg/log > ./pkg/log/README.md

proxytool: zitadel-actions-roles-$(OSARCH)

$(GOPHERSERVER):
	GOOS=$(word 4,$(subst -, ,$@)) GOARCH=$(word 5,$(subst -, ,$(subst .exe,,$@))) CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o ./$@ ./cmd/server/$<

%-$(VERSION).zip: %.exe
	zip $@ $<

%-$(VERSION).zip: %
	zip $@ $<

clean-extra-files:
	rm -f versioninfo.json
	rm -f *.manifest
	rm -f *.syso

clean-packages:
	rm -f zitadel-actions-roles-*

clean: clean-extra-files clean-packages

rel:
	zip $@

build-all-but-windows: $(GOPHERSERVER)

release: $(foreach bin,$(GOPHERSERVER),$(subst .exe,,$(bin))-$(VERSION).zip $(bin))

rm: $(foreach bin,$(GOPHERSERVER),$(subst .exe,,$(bin))-$(VERSION).zip $(bin))

generate-manifest:
	VERSION=$(VERSION) CGO_ENABLED=0 go run scripts/gen/manifest.go

generate-translations:
	VERSION=$(VERSION) CGO_ENABLED=0 go generate internal/translations/translations.go

generate: generate-translations generate-manifest

copy-translations:
	cp -f internal/translations/locales/sl-SI/out.gotext.json internal/translations/locales/sl-SI/messages.gotext.json

build: proxytool $(GOPHERSERVER)

buildone: proxytool

install: proxytool

run-dev:
	go run -ldflags "$(shell echo $(LDFLAGS) | sed "s/-s -w//g")" ./cmd/server/main.go -config ./config.yml -log-level debug

run-prod:
	go run -ldflags "$(LDFLAGS)" ./cmd/server/main.go -config ./config.yml

run: run-dev

.PHONY: build
all: clean build-all-but-windows

