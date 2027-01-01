GO = go
GOFLAGS = 
FUZZTIME = 30s

.PHONY: all
all: loxogon loxogon-wasm

.PHONY: run-loxogon
run-loxogon:
	$(GO) -C loxogon/cmd/loxogon run .

.PHONY: loxogon
loxogon:
	$(GO) -C loxogon/cmd/loxogon build $(GOFLAGS) 

.PHONY: loxogon-wasm
# VAR=val cmd syntax doesn't work on Windows, this requires GNU Make
loxogon-wasm: export GOOS=js
loxogon-wasm: export GOARCH=wasm
loxogon-wasm:
	$(GO) -C loxogon/cmd/wasm build $(GOFLAGS) -o ../../../playground/loxogon.wasm

.PHONY: test
test:
	$(GO) -C loxogon test $(GOFLAGS) ./...

.PHONY: fuzz
fuzz:
	$(GO) -C loxogon test $(GOFLAGS) ./parser -fuzz=FuzzParse -fuzztime=$(FUZZTIME)

.PHONY: build-dll
build-dll:
	cmake -DCMAKE_C_COMPILER=clang -S doubly-linked-list/ -B doubly-linked-list/build
	cmake --build doubly-linked-list/build

.PHONY: run-dll
run-dll: build-dll
	./doubly-linked-list/build/doubly-linked-list
