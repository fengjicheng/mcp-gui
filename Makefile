GO ?= go

export GOTOOLCHAIN := local
export GOPROXY := https://goproxy.cn,direct

.PHONY: build vet test race check clean

build:
	$(GO) build ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test -count=1 ./...

race:
	CGO_ENABLED=1 $(GO) test -race -count=1 ./...

check: build vet test race

clean:
	rm -f sap-gui-mcp.exe

