# Browser build. The terminal version needs none of this: go run .
#
#   make        build web/ and serve it at http://localhost:8765
#   make web    just build it

PORT ?= 8765
GOROOT := $(shell go env GOROOT)
# lib/wasm since Go 1.24, misc/wasm before.
EXEC := $(firstword $(wildcard $(GOROOT)/lib/wasm/wasm_exec.js $(GOROOT)/misc/wasm/wasm_exec.js))

.PHONY: serve web clean

serve: web
	cd web && python3 -m http.server $(PORT)

web:
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o web/game.wasm .
	cp $(EXEC) web/wasm_exec.js

clean:
	rm -f web/game.wasm web/wasm_exec.js
