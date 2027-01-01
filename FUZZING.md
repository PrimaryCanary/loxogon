# Fuzzing Loxogon

The parser package contains a Go native fuzz test, `FuzzParse`. It feeds source
text through the lexer and parser and looks for unexpected panics. Lexing and
parsing errors are expected for malformed generated programs and are ignored.
The interpreter is not run because arbitrary programs can contain unbounded
loops.

## Run it

From the repository root, run `make fuzz` for a 30 second fuzzing session. To
choose a different duration or run the test directly:

```sh
cd loxogon
go test ./parser -fuzz=FuzzParse -fuzztime=2m
```

The seed inputs in `parser/fuzz_test.go` are also exercised by ordinary test
runs. Add small source examples there when you want to broaden the starting
corpus.

## Keep a discovered bug

When Go finds an input that crashes the fuzz target, it writes the reproducer
into `loxogon/parser/testdata/fuzz/FuzzParse/`. That file is part of the test
corpus: `go test ./parser` will replay it on every run, including after the bug
is fixed. Commit the reproducer with the fix. If a bug is found outside the
fuzzer, add its minimized source as another `f.Add("...")` seed (or save a Go
fuzz corpus file in that same directory) so it remains reproducible.

Go's generated corpus files use a small text format beginning with
`go test fuzz v1`; preserve that format when adding one manually. A failing
corpus entry is replayed as a test case, so it should only be removed when the
behavior is intentionally no longer relevant.
