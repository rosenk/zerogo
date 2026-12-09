# ZeroGo (`zerogo`)

An independent, from-scratch, **zero-GC**, **zero-external-toolchain** native compiler for **100% standard Go** (zero extra syntax), written in [FinCore](https://github.com/fincore-lang/fincore).

ZeroGo compiles unmodified Go packages directly into tiny static Linux x86-64 ELF64 binaries with DWARF v4 debug info (no GCC, no LLVM, no `as`/`ld`, no tracing garbage collector) while catching classes of bugs at compile time that official `go build` silently accepts.

## Highlights (`v0.9.0` — Go 1.27.5 Target)

- **100% Standalone Single Executable (~1.26 MB):** embeds **83 Go 1.27.5 stdlib files across 51 packages** — including **35 upstream Go 1.27.5 packages** (`errors` + `errors/join.go`, `unicode/utf8`, `unicode/utf16`, `cmp`, `slices` PDQSort + `zsortanyfunc.go` + `iter.go`, `maps` + `iter.go`, `sort`, `bufio`, `math` + `math/bits`, `internal/byteorder`, `hash`, `hash/fnv`, `hash/adler32`, `hash/crc32`, `hash/crc64`, `container/heap`, `container/list`, `container/ring`, `path`, `encoding/base64`, `encoding/base32`, `encoding/hex`, `encoding/binary` (`varint.go`), `encoding/csv`, `encoding/pem`, `crypto/md5`, `crypto/sha1`, `crypto/sha256`, `crypto/sha512`, `crypto/subtle`, `crypto/internal/constanttime`, `crypto/internal/fips140/{sha256,sha512,subtle}`, `crypto/internal/fips140deps/byteorder`) plus `fmt`, `unicode`, `iter`, `crypto`, `crypto/hmac`, `strings`, `bytes`, `strconv`, `io`, `sync`, `sync/atomic` (with `Pointer[T]`), `internal/bytealg` — directly inside `bin/zerogo` via FinCore `embedBytes("std.bin")` with `//go:build` evaluation. Zero installed Go, zero GCC/LLVM, zero external files on disk.
- **Generic Receiver Methods, Method Values & Expressions, Real `panic`/`recover` Stack Unwinding & Runtime `fmt`:** monomorphized generic methods (`func (s *Stack[T]) Push(v T)`, `sync/atomic.Pointer[T]`), concrete & interface method values (`obj.Method`, `w.Write`), method expressions (`T.M`, `(*T).M`, `(*Stack[int]).Push`), runtime LIFO `defer` closure stack + `PanicFrame` unwinding with `panic(v)` / `recover()` & named return updates, `crypto/internal/constanttime.boolToUint8` compiler intrinsic, `const len("str")`/`len(arr)` folding, immutable `string([]byte)` copy semantics, and lazy-loaded runtime `std/fmt` (`Sprintf`, `Sprint`, `Sprintln`, `Errorf`, `Fprintf`, `Fprint`, `Fprintln`, `Stringer`) while keeping `fmt.Print`/`Println`/`Printf` zero-heap intrinsics.
- **Real Go 1.27.5 Stdlib Bug Caught Statically (`[ZGO-E001]`):** compiling upstream `encoding/pem/pem.go` caught an unclosed `io.WriteCloser` (`b64 := base64.NewEncoder(...)`) on the error-return path at line 308 — fixed in ZeroGo's embedded `std/encoding/pem/pem.go`!
- **Generic Types, Go 1.23–1.27 Range-Over-Function Iterators & Full Multi-Return/Struct ABI:** monomorphized generic structs & type aliases (`Pair[A, B]`, `iter.Seq[V]`, `iter.Seq2[K, V]`), Go 1.23–1.27 `for [k [, v]] := range seq` yield-closure lowering (`slices.Backward`, `slices.Values`, `slices.Sorted`, `slices.Chunk`, `maps.Keys`/`Values`/`Collect`), 3-index slicing (`s[lo:hi:max]`), inferred-length `[...]T{...}` arrays, multi-word map values, `[]rune(s)` / `string([]rune)` UTF-8 roundtrip, 1–8 value returns & by-value struct/array returns (up to 64 B per slot, e.g. `[32]byte` SHA-256 / `[64]byte` SHA-512), value-receiver slice/struct interface boxing & embedded-interface method promotion (`sort.Reverse`), forward-referenced type layout resolution, and qualified package type conversions (`sort.IntSlice(nums)`).
- **Closures, Function Values, Go Generics & SSE2 `float32`/`float64`:** 16-byte `{fnPtr, envPtr}` closures & zero-thunk top-level function values (`OpMakeClosure`/`OpCallIndirect`/`OpLoadEnv`) with Andersen escape-analyzed capture cells (Go 1.22+ per-iteration loop variable capture), 5-type-parameter AST monomorphization with map/func constraint inference & generic callback inference (`slices.SortFunc(s, cmp.Compare)`), NaN-exact SSE2 `float32` + `float64` & hex float literals (`0x1.8p+3`), `copy` builtin, `fallthrough`, labeled `break`/`continue`, `*[N]T` auto-deref, zero-copy array/struct `==`, and whole-program dead-function pruning (`PruneDeadFuncs`).
- **Direct MIR → Optimizer → Register Allocator → x86-64 Pipeline:** compiles multi-package Go AST → typed CFG MIR (`gomir/`) → Andersen points-to & linear analysis → constant folding / copy-prop / DCE / small-slice stack promotion → loop-weighted callee-saved hardware register allocator (`RBX, R12..R15`) → fused compare-branch & direct x86-64 machine code (`gocodegen/mir_x64.fc`).
- **5-Tier Zero-GC Memory Engine** (powered by `gomir/` + whole-program Andersen points-to + Inferred Linear Types):
  - **Tier 0 (Stack):** non-escaping allocations and small constant `make([]T, N)` stay on the stack frame (0 heap, 0 RC).
  - **Tier 1 (Scoped Bump Region):** LIFO/temporary allocations reclaim in **O(1)** (3 instructions on return) with zero GC pauses.
  - **Tier 2 (Inferred Linear, 0-RC):** uniquely owned non-LIFO allocations use a 16 KiB BiBOP slab with **zero reference-count ops** and automatic `RtBibopFree` on `delete(m, k)`.
  - **Tier 2 (BiBOP-RC Fallback):** shared non-LIFO acyclic allocations use 16 KiB BiBOP size-class pages (`page = ptr & ~0x3FFF`) with O(1) interior-pointer RC and **0 bytes per-object header**.
  - **Tier 3 (Cycle ORC):** escaping cyclic types detected statically via type-graph SCC (`[ZGO-W004]`).
- **Standalone Static Go Linter (`zerogo lint`):** use ZeroGo purely as a fast (<2 ms) whole-program Go linter even without emitting binaries:
  - **Compile-time errors (logically buggy Go):** `[ZGO-E001]` path-sensitive resource leaks, `[ZGO-E002]` static OOB, `[ZGO-E003]` direct & Andersen alias-aware goroutine data races, `[ZGO-E004]` `--no-heap` violation, `[ZGO-E005]` double-close.
  - **Actionable warnings (valid Go with cheaper zero-RC/zero-heap alternatives):** `[ZGO-W001]` aliased non-LIFO RC fallback, `[ZGO-W002]` escaping heap allocation inside loop, `[ZGO-W003]` pointer escaping into global variable, `[ZGO-W004]` escaping cyclic type.
- **Strict `--no-heap` Mode:** statically verifies **zero dynamic heap allocations** (`[ZGO-E004]`), bringing FinCore-grade determinism to standard Go.
- **Whole-Program & Per-Call-Site Interface Devirtualization:** monomorphic interfaces (and monomorphic call sites of polymorphic interfaces) compile to direct static calls; remaining polymorphic sites use inline type-ID dispatch with zero vtable bloat.
- **Static Supply-Chain Audit (`zerogo audit`):** infers per-function and package capabilities (`Pure`, `Stdio`, `FS`, `Net`, `Exec`, `Unsafe`, `Reflect`, `Concur`), type acyclicity, devirtualization, bounds-check elimination, and 5-tier memory classification.

## Measured Results vs `go build -ldflags="-s -w"` (Go 1.27.5)

All 11 examples produce **bit-for-bit identical `stdout`** to official `go build`:

| Example | `zerogo` size | `go -s -w` | Size ratio | `zerogo` time | `go` time | Notes |
|---|---:|---:|---:|---:|---:|---|
| [examples/hello.go](examples/hello.go) | **1,388 B** | 1,532,064 B | **1,103.8×** | — | — | `--no-heap` PASS |
| [examples/fib.go](examples/fib.go) | **2,420 B** | 1,532,064 B | **633.1×** | **0.40 ms** | 2.03 ms | **5.1× faster**, `--no-heap` PASS |
| [examples/quicksort.go](examples/quicksort.go) | **4,778 B** | 1,532,064 B | **320.6×** | **0.42 ms** | 2.37 ms | **5.6× faster**, `--no-heap` PASS |
| [examples/shapes/](examples/shapes/main.go) *(2 files, interfaces, maps, 50k scoped allocs)* | **9,306 B** | 1,544,352 B | **166.0×** | 12.34 ms | 7.17 ms | `--no-heap` PASS, 0 lint warnings |
| [examples/bibop_cache.go](examples/bibop_cache.go) *(500 BiBOP allocs + call-site devirt)* | **4,885 B** | 1,532,064 B | **313.6×** | **0.57 ms** | 2.50 ms | **4.4× faster** |
| [examples/linear_drop.go](examples/linear_drop.go) *(100,000 map insert+delete cycles)* | **3,479 B** | 1,536,160 B | **441.6×** | **10.28 ms** | 17.39 ms | **1.69× faster**, **264 KB RSS** vs **3,672 KB** (**13.9× less RAM**) |
| [examples/stdlib_demo.go](examples/stdlib_demo.go) *(8 embedded Go stdlib packages incl. upstream `sort`, standalone exe)* | **90,287 B** | 1,601,696 B | **17.7×** | — | — | **100% standalone** (`env -i`, reachability DCE) |
| [examples/upstream_stdlib.go](examples/upstream_stdlib.go) *(11 unmodified upstream Go 1.27.5 pkgs: `utf8`, `cmp`, `slices` PDQSort, `bits`, `fnv`, `adler32`, `errors.Join`, `list`, `ring`)* | **114,506 B** | 1,573,024 B | **13.7×** | — | — | **100% standalone** (`env -i`, generics + SSE2 NaN) |
| [examples/closures_and_encoding.go](examples/closures_and_encoding.go) *(closures, `slices.SortFunc(cmp.Compare)`, `maps`, `crc64`, `path`, `base64`, `base32`, `hex.Dump`, `math`, `float32`)* | **144,258 B** | 1,581,216 B | **11.0×** | — | — | **100% standalone** (`env -i`) |
| [examples/iterators_and_crypto.go](examples/iterators_and_crypto.go) *(generic types, Go 1.27 range-over-func iterators, `utf16`, `bufio`, `binary`, `sort.Stable`/`Reverse`, `crc32`, FIPS-140 `sha256`/`sha512`, `hmac`, `subtle`)* | **241,318 B** | 1,884,320 B | **7.8×** | — | — | **100% standalone** (`env -i`) |
| [examples/methods_panic_and_csv.go](examples/methods_panic_and_csv.go) *(generic methods, `atomic.Pointer[T]`, method values/exprs, `defer`+`panic`/`recover` unwind, `fmt.Sprintf`/`Errorf`, `csv`, `pem`, `md5`, `sha1`)* | **297,987 B** | 1,908,896 B | **6.4×** | — | — | **100% standalone** (`env -i`, 51 embedded Go 1.27.5 pkgs) |

## Quickstart

Requires [FinCore](https://github.com/fincore-lang/fincore) (`finc` v0.52.2+):

```bash
make build
make test

# Compile a multi-file Go package with zero heap guarantee
./bin/zerogo build --no-heap -v -o /tmp/shapes examples/shapes
/tmp/shapes

# Run as a pure static Go linter (0 codegen, <2 ms, errors + ZGO-W001..W004 warnings)
./bin/zerogo lint examples/bibop_cache.go
./bin/zerogo lint --strict examples/shapes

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

See [DESIGN.md](./DESIGN.md) for the full architecture and roadmap, and [HANDOFF.md](./HANDOFF.md) for current engineering status and next steps.
