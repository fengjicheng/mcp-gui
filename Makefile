.PHONY: build test clean

build:
	go build -o sap-gui-mcp.exe

test:
	go test ./...

clean:
	rm -f sap-gui-mcp.exe
