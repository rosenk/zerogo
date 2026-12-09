# ZeroGo (`zerogo`)

An independent, from-scratch, **zero-GC**, **zero-external-toolchain** native compiler for **100% standard Go** (zero extra syntax), written in [FinCore](https://github.com/fincore-lang/fincore).

ZeroGo compiles unmodified Go packages directly into tiny static Linux x86-64 ELF64 binaries with DWARF v4 debug info (no GCC, no LLVM, no `as`/`ld`, no tracing garbage collector) while catching classes of bugs at compile time that official `go build` silently accepts.

## Highlights (`v0.3.0`)

- **5-Tier Zero-GC Memory Engine** (powered by `gomir/` + whole-program Andersen points-to + Inferred Linear Types):
  - **Tier 0 (Stack):** non-escaping allocations stay on the stack frame (0 heap, 0 RC).
  - **Tier 1 (Scoped Bump Region):** LIFO/temporary allocations reclaim in **O(1)** (3 instructions on return) with zero GC pauses.
  - **Tier 2 (Inferred Linear, 0-RC):** uniquely owned non-LIFO allocations use a 16 KiB BiBOP slab with **zero reference-count ops**.
  - **Tier 2 (BiBOP-RC):** shared non-LIFO acyclic allocations use 16 KiB BiBOP size-class pages (`page = ptr & ~0x3FFF`) with O(1) interior-pointer RC and **0 bytes per-object header**.
  - **Tier 3 (Cycle ORC):** escaping cyclic types detected statically via type-graph SCC (`[ZGO-W004]`).
- **Strict `--no-heap` Mode:** statically verifies **zero dynamic heap allocations** (`[ZGO-E004]`), bringing FinCore-grade determinism to standard Go.
- **Whole-Program & Per-Call-Site Interface Devirtualization:** monomorphic interfaces (and monomorphic call sites of polymorphic interfaces) compile to direct static calls; remaining polymorphic sites use inline type-ID dispatch with zero vtable bloat.
- **Catches More Bugs Than `go build`:**
  - `[ZGO-E001]` Path-sensitive resource leaks (unclosed types implementing `Close()` on any CFG branch).
  - `[ZGO-E002]` Static negative / out-of-bounds constant indices.
  - `[ZGO-E003]` Direct & Andersen alias-aware goroutine data races (`p := &x; go func() { *p = 1 }()`).
  - `[ZGO-E004]` `--no-heap` violation (non-LIFO heap allocation forbidden).
  - `[ZGO-E005]` Path-sensitive double-close of linear resources.
- **Static Supply-Chain Audit (`zerogo audit`):** infers per-function and package capabilities (`Pure`, `Stdio`, `FS`, `Net`, `Exec`, `Unsafe`, `Reflect`, `Concur`), type acyclicity, devirtualization, bounds-check elimination, and 5-tier memory classification.

## Measured Results vs `go build -ldflags="-s -w"`

All examples produce **bit-for-bit identical `stdout`** to official `go build`:

| Example | `zerogo` size | `go build -s -w` | Ratio | `--no-heap` |
|---|---:|---:|---:|---|
| [examples/hello.go](examples/hello.go) | **1,228 B** | 1,532,064 B | **1,247× smaller** | PASS (0 heap) |
| [examples/fib.go](examples/fib.go) | **1,828 B** | 1,536,160 B | **840× smaller** | PASS (0 heap) |
| [examples/quicksort.go](examples/quicksort.go) | **2,970 B** | 1,532,064 B | **515× smaller** | PASS (0 heap) |
| [examples/shapes/](examples/shapes/main.go) *(multi-file, interfaces, maps, 50k scoped-region allocs)* | **6,059 B** | 1,544,352 B | **254× smaller** | PASS (0 heap) |
| [examples/bibop_cache.go](examples/bibop_cache.go) *(500 BiBOP 16 KiB slab allocs + call-site devirt)* | **3,973 B** | 1,536,160 B | **386× smaller** | Uses BiBOP slab |

## Quickstart

Requires [FinCore](https://github.com/fincore-lang/fincore) (`finc` v0.52.2+):

```bash
make build
make test

# Compile a multi-file Go package with zero heap guarantee
./bin/zerogo build --no-heap -v -o /tmp/shapes examples/shapes
/tmp/shapes

# Run whole-program static audit (capabilities, devirt, 5-tier memory, leaks/races)
./bin/zerogo audit examples/shapes
./bin/zerogo audit examples/bibop_cache.go

# Compile with DWARF v4 debug info for GDB
./bin/zerogo build -g -o /tmp/shapes_dbg examples/shapes
gdb -ex "b main.main" /tmp/shapes_dbg
```

## Architecture

- `gopool/` — arena string interner, file table, diagnostics
- `golex/` — spec-compliant Go lexer with automatic semicolon insertion (ASI)
- `goast/` — Go parser (packages, structs, interfaces, maps, slices, `defer`, `go`, `switch`, `for range`, etc.)
- `gotype/` — multi-file typechecker, type-graph acyclicity, capability inference, bounds-check elimination
- `gomir/` — typed CFG MIR, whole-program Andersen points-to/devirtualization solver, path-sensitive linear & alias-race checker
- `gocodegen/` — direct x86-64 machine code emitter, open-addressing hash map runtime (`rt_map.fc`), 16 KiB BiBOP slab + interior-pointer RC runtime (`rt_bibop.fc`), static ELF64 + DWARF v4 linker (`elf.fc`)

See [DESIGN.md](./DESIGN.md) for the full architecture and roadmap.
