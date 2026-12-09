# ZeroGo (`zerogo`)

An independent, from-scratch, **zero-GC**, **zero-external-toolchain** native compiler for **100% standard Go** (zero extra syntax), written in [FinCore](https://github.com/fincore-lang/fincore).

ZeroGo compiles unmodified Go packages directly into tiny zero-GC native executables — **Linux x86-64 ELF64** (with DWARF v4 debug info), **WebAssembly 1.0 + WASI Preview 1 (`.wasm`)**, **Raspberry Pi Pico RP2040 ARMv6-M Thumb-16 (`.uf2`)**, and **Arduino Micro / ATmega32U4 8-bit AVR (`.hex`)** — with **no GCC, no LLVM, no TinyGo, no `as`/`ld`, and no tracing garbage collector**, while catching classes of bugs at compile time that official `go build` silently accepts.

## Highlights (`v0.14.0` — Go 1.27.5 Target + Multi-Device TinyGo Alternative)

- **Multi-Device Zero-LLVM, Zero-GC Backends Directly From ZeroGo MIR (`--target=linux-amd64|wasm32|rp2040|avr`):**
  - **`--target=wasm32` (`gocodegen/mir_wasm.fc`):** native WebAssembly 1.0 + WASI Preview 1 `.wasm` emitter with structured CFG dispatch, 64-bit Go value semantics (zero struct-offset divergence!), `call_indirect` closure table, maps, interfaces, `fmt.Print*`, UTF-8 runes, `defer`, and automatic JS-callable exports for PascalCase Go functions. **10/10 unmodified Go 1.27.5 examples** (including `encoding/base64`, `encoding/hex`, `encoding/binary`, `crypto/sha256`, `crypto/sha512`, `bufio`, `slices`, `maps`, `iter.Seq` iterators, closures, generics, interfaces) execute on Node.js V8 WASI with **100% bit-for-bit identical stdout vs Go 1.27.5** — with `hello.go` at **2,003 bytes (2.0 KB)** (**>1,000× smaller** than Go WASI `2.1 MB`, **10× smaller** than TinyGo)!
  - **`--target=rp2040` (`gocodegen/mir_rp2040.fc`):** native ARMv6-M Cortex-M0+ Thumb-16 emitter + PC-relative literal pool + RP2040 `boot2_generic_03h` (exact MPEG-2 CRC32) + 48-entry Vector Table + `Reset_Handler` + RP2040 SIO 8-cycle hardware divider (`0xD0000060`) + Microsoft **UF2** packager (RP2040 Family ID `0xE48BFF56`) + compile-time **264 KiB SRAM / WCSE** verification! Compiles unmodified bare-metal Go MMIO ([examples/rp2040_blink.go](examples/rp2040_blink.go)) to **1,052 B Flash / 2,560 B UF2** with `--no-heap`, verified by an in-process ARMv6-M Thumb-16 VM!
  - **`--target=avr` (`gocodegen/mir_avr.fc`):** native ATmega32U4 (Arduino Micro/Leonardo) 8-bit AVR emitter + 43-entry Vector Table + `Reset_Handler` (WDT disable + `.bss` zero) + 32-bit software math + linker-level branch/call relaxation (`CALL→RCALL`, `JMP→RJMP`) + **Intel HEX (`.hex`)** packager + compile-time **28 KiB Flash & 2560 B SRAM** verification! Compiles unmodified bare-metal Go MMIO ([examples/avr_blink.go](examples/avr_blink.go)) to **1,896 B Flash / 305 B SRAM** with `--no-heap`, verified by a bit-accurate in-process ATmega32U4 AVR VM!
  - **Same Static Verifier Across Every Target:** all 4 targets run ZeroGo's full relational `vrange.fc`, linear resource, typestate, termination, and `--no-heap` verifier before emitting a single byte!

- **Flix-Style Lattice Datalog Relational Dependent Types & BCE (`gomir/vrange.fc`, ZERO new Go syntax!):**
  - Ported from FinCore's `compiler/mir/vrange.fc` directly onto ZeroGo's MIR: combines signed integer intervals `[lo, hi]`, relational orders (`LT`/`LE`/`EQ`), symbolic affine offsets (`dst == base ± k`), sequence `len`/`cap` bindings, Go BCE hint post-access refinement (`_ = b[7]`), and monotonic loop widening!
  - **Catches 6 classes of real Go bugs at compile time** that official Go 1.27.5 `go build` silently compiles: off-by-one loops (`for i := 0; i <= len(s); i++ { s[i] }`, `[ZGO-E002]`), negative/inverted slice bounds (`lo > hi`, `[ZGO-E002]`), relational div-by-zero (`if a == b { x / (a - b) }`, `[ZGO-E008]`), invalid `make([]T, l, c)` (`l > c` or `< 0`) and negative shifts (`x << sh` with `sh < 0`, `[ZGO-E010]`), and impossible transitive branches (`a < b && b < c && a >= c`, `[ZGO-W006]`).
  - **Eliminates real runtime bounds checks across unmodified Go 1.27.5 stdlib:** **+89** extra relational BCE proofs in `examples/net_crypto_and_gzip.go` (409/1470 total), **+35** in `examples/closures_and_encoding.go`, **+30** in `examples/iterators_and_crypto.go`, **+28** in `examples/echo_server`!

- **100% Standalone Single Executable (~1.77 MB):** embeds **142 Go 1.27.5 stdlib files across 68 packages** — including **44 unmodified upstream Go 1.27.5 packages** plus **real cooperative epoll fibers (`internal/zfiber`), `context`, `sync` (`Mutex`, `RWMutex`, `WaitGroup`, `Once`), `net` (non-blocking `epoll` TCP), `syscall`, `os`, `time`** — directly inside `bin/zerogo` via FinCore `embedBytes("std.bin")` with `//go:build` evaluation. Zero installed Go, zero GCC/LLVM, zero libc, zero external files on disk.
- **Real Zero-GC Go Concurrency Over One-Shot Delimited Continuations (FinCore Effect/Fiber Model):**
  - Modeled directly after FinCore's algebraic `Sched` effect and `std/fiber/fiber.fc`: **3 tiny x86-64 one-shot delimited continuation primitives** (`RtContStart`, `RtContYield`, `RtContResume` in `gocodegen/rt_eff.fc`, ~15 ns context switch, per-fiber isolated Tier-1 bump regions & `defer`/`panic` chains) power a transparent cooperative `epoll` fiber scheduler (`std/internal/zfiber/`) for 100% unmodified Go code!
  - Full Go concurrency syntax & runtime: `go func() { ... }()`, buffered & unbuffered `chan T` (including 0-byte `chan struct{}` / `chan token`), `<-chan T` / `chan<- T`, `make(chan T [, cap])`, `close(ch)`, `len(ch)`/`cap(ch)`, `ch <- v`, `<-ch`, `v, ok := <-ch`, `for v := range ch`, `select { case ...: default: }`, `context.WithCancel` / `WithCancelCause` / `WithValue`, non-blocking `epoll` `net.Listen`/`Accept`/`Dial`/`Read`/`Write`/`Close`, and **unmodified `golang.org/x/sync/errgroup v0.25.0`**!
  - **Real Concurrent TCP Echo Server (`examples/echo_server/`):** compiles unmodified Go + vendored `golang.org/x/sync/errgroup` (`WithContext`, `SetLimit`, `Go`, `Wait`) to a **168 KB** zero-GC native ELF64 binary vs **2.31 MB** Go 1.27.5 (**13.7× smaller**) with **100% bit-for-bit identical output**!
- **MIR-Level Dependent-Type Kernel Syscall Contracts (`[ZGO-E010]`):**
  - Brings FinCore-style dependent contracts under standard Go syntax (zero new keywords!): `OpSyscall` carries Linux kernel ABI contracts (`SYS_OPENAT`/`SYS_SOCKET`/`SYS_ACCEPT4`/`SYS_MMAP` produce linear handles, `SYS_CLOSE`/`SYS_MUNMAP`/`SYS_SHMDT` consume linear handles, `SYS_READ`/`SYS_WRITE` enforce `fd >= 0` & `0 <= n <= len(buf)`, `SYS_BIND`/`SYS_CONNECT` enforce `addrLen >= 16`), verified interprocedurally at call sites (`[ZGO-E010]`) and anchoring linear resource inference mathematically!
- **Real Linux TCP Networking, FIPS-140 AES-GCM/CTR, `net/url` & `compress/flate`+`zlib`+`gzip`:**
  - Pure Linux syscall TCP sockets (`net.Listen`, `net.Dial`, `Accept`, `Read`/`Write`/`Close`, `:0` ephemeral ports via `getsockname`) with automatic `[ZGO-E001]`/`[ZGO-E005]` compile-time connection & listener leak protection.
  - Full Go 1.26/1.27 `new(expr)` support (`new(*u)` in `net/url.Clone`), Go 1.17+ `(*[N]T)(slice)` conversions & `(*[N]T)[:]` / `len(*[N]T)` in FIPS-140 AES-CTR/GCM, forwarding multi-return interface boxing, cross-file package-level constant resolution (`compress/flate`), and FinCore `std/path` + `std/bytes` integration.
- **Deep Principle-Based Static Verification (`gomir/linear.fc` + `gomir/verify.fc`, ZERO hardcoded type or method names!):**
  - **Inferred Linear Resources (`[ZGO-E001]`, `[ZGO-E005]` — ZERO hardcoded `"Close"`!):** derives must-release linear resource types purely from MIR semantics via 4 principles: (1) OS kernel handle release (`OpSyscall` `SYS_CLOSE`/`SYS_MUNMAP`/`SYS_SHMDT` call-graph fixed point — automatically catches `*os.File` & `*net.TCPConn`), (2) 1-way monotonic consuming typestate (`r.fd = -1` / guarded 1-way terminal flag — catches custom `Dispose()`/`Retire()` resources), (3) buffered-flush finalizers (conditional `OpIfaceCall` + buffer counter reset to 0 — catches `*bufio.Writer.Flush()`), and (4) compositional wrapper & interface fixed-point propagation (`net.Conn`, `io.WriteCloser`, `gzip.Writer`, `zlib.Writer`), with Go `(T, error)`, comma-ok `(res, ok)`, and constructor-failure path refinement.
  - **Inferred 2-State Linear Typestate Protocol (`[ZGO-E001]`, `[ZGO-E005]`):** automatically infers complementary `(Acquire, Release)` method pairs directly from MIR field-state transitions (`r.f = nonzero` / `r.f = 0`) on *any* Go struct type — automatically catching leaks and double-acquires on both `sync.Mutex` (`Lock`/`Unlock`) AND arbitrary user-defined guards/transactions with zero special-casing!
  - **CFG & Call-Graph Progress / Termination (`[ZGO-E006]`, `[ZGO-E007]`):** Cooper-Harvey-Kennedy dominance-based natural-loop analyzer catches guaranteed infinite loops with no exit/side-effect (`for {}`) or loop-invariant local exit conditions (`for i := 0; i < n; {}`), plus call-graph SCC fixed-point detection of unconditional direct & mutual infinite recursion (`ping() -> pong() -> ping()`).
  - **Path-Sensitive Value & Nullness Abstract Interpretation (`[ZGO-E008]`, `[ZGO-E009]`, `[ZGO-W006]`, `[ZGO-W007]`):** branch-refined lattice catches guaranteed integer division/modulo by zero (`if d == 0 { return x / d }`), guaranteed nil pointer dereferences (`if p == nil { return p.V }`), unreachable code (`[ZGO-W006]`), and redundant self-operations (`x == x`, `x = x` on non-floats, preserving IEEE-754 `f != f` NaN checks).
- **Real Linux Syscall Runtime (`std/syscall`, `std/os`, `std/time`):** raw x86-64 `OpSyscall` intrinsic + `_start` `argc`/`argv`/`envp` capture powering zero-libc `os.Create`/`Open`/`Read`/`Write`/`Close`/`ReadFile`/`WriteFile`/`Remove`/`Args`/`Getenv`/`LookupEnv`/`Exit`, `time.Now` (realtime + monotonic), `time.Since`, `time.Sleep`, and `syscall.Syscall6`.
- **`go.mod` Module Resolver + Recursive `zerogo lint ./...` (`gomod.fc`):** parses `go.mod` (`module`, `require`, `replace`), resolves local module packages, `replace` paths, `vendor/`, and `$GOMODCACHE`, and recursively lints multi-package Go repositories via `zerogo lint [--strict] ./...`.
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
- **Standalone Static Go Linter (`zerogo lint` / `zerogo lint ./...`):** use ZeroGo purely as a fast (<2 ms) whole-program Go linter even without emitting binaries:
  - **Compile-time errors (logically buggy Go):** `[ZGO-E001]` path-sensitive resource & inferred-typestate leaks, `[ZGO-E002]` static OOB, `[ZGO-E003]` direct & Andersen alias-aware goroutine data races, `[ZGO-E004]` `--no-heap` violation, `[ZGO-E005]` double-close / double-acquire, `[ZGO-E006]` guaranteed infinite loops, `[ZGO-E007]` unconditional direct/mutual infinite recursion, `[ZGO-E008]` guaranteed division by zero, `[ZGO-E009]` guaranteed nil pointer dereference.
  - **Actionable warnings (valid Go with cheaper zero-RC/zero-heap or cleaner alternatives):** `[ZGO-W001]` aliased non-LIFO RC fallback, `[ZGO-W002]` escaping heap allocation inside loop, `[ZGO-W003]` pointer escaping into global variable, `[ZGO-W004]` escaping cyclic type, `[ZGO-W006]` unreachable code, `[ZGO-W007]` redundant self-operation / self-assignment.
- **Strict `--no-heap` Mode:** statically verifies **zero dynamic heap allocations** (`[ZGO-E004]`), bringing FinCore-grade determinism to standard Go.
- **Whole-Program & Per-Call-Site Interface Devirtualization:** monomorphic interfaces (and monomorphic call sites of polymorphic interfaces) compile to direct static calls; remaining polymorphic sites use inline type-ID dispatch with zero vtable bloat.
- **Static Supply-Chain Audit (`zerogo audit`):** infers per-function and package capabilities (`Pure`, `Stdio`, `FS`, `Net`, `Exec`, `Unsafe`, `Reflect`, `Concur`), type acyclicity, devirtualization, bounds-check elimination, and 5-tier memory classification.

## Measured Results vs `go build -ldflags="-s -w"` (Go 1.27.5)

All 14 examples produce **bit-for-bit identical `stdout`** to official `go build`:

| Example | `zerogo` size | `go -s -w` | Size ratio | `zerogo` time | `go` time | Notes |
|---|---:|---:|---:|---:|---:|---|
| [examples/hello.go](examples/hello.go) | **1,420 B** | 1,532,064 B | **1,078.9×** | — | — | `--no-heap` PASS |
| [examples/fib.go](examples/fib.go) | **2,468 B** | 1,532,064 B | **620.8×** | **0.40 ms** | 2.03 ms | **5.1× faster**, `--no-heap` PASS |
| [examples/quicksort.go](examples/quicksort.go) | **4,826 B** | 1,532,064 B | **317.5×** | **0.42 ms** | 2.37 ms | **5.6× faster**, `--no-heap` PASS |
| [examples/shapes/](examples/shapes/main.go) *(2 files, interfaces, maps, 50k scoped allocs)* | **9,338 B** | 1,544,352 B | **165.4×** | 12.34 ms | 7.17 ms | `--no-heap` PASS, 0 lint warnings |
| [examples/bibop_cache.go](examples/bibop_cache.go) *(500 BiBOP allocs + call-site devirt)* | **4,933 B** | 1,532,064 B | **310.6×** | **0.57 ms** | 2.50 ms | **4.4× faster** |
| [examples/linear_drop.go](examples/linear_drop.go) *(100,000 map insert+delete cycles)* | **3,527 B** | 1,536,160 B | **435.5×** | **10.28 ms** | 17.39 ms | **1.69× faster**, **264 KB RSS** vs **3,672 KB** (**13.9× less RAM**) |
| [examples/stdlib_demo.go](examples/stdlib_demo.go) *(8 embedded Go stdlib packages incl. upstream `sort`, standalone exe)* | **90,319 B** | 1,601,696 B | **17.7×** | — | — | **100% standalone** (`env -i`, reachability DCE) |
| [examples/upstream_stdlib.go](examples/upstream_stdlib.go) *(11 unmodified upstream Go 1.27.5 pkgs: `utf8`, `cmp`, `slices` PDQSort, `bits`, `fnv`, `adler32`, `errors.Join`, `list`, `ring`)* | **114,554 B** | 1,573,024 B | **13.7×** | — | — | **100% standalone** (`env -i`, generics + SSE2 NaN) |
| [examples/closures_and_encoding.go](examples/closures_and_encoding.go) *(closures, `slices.SortFunc(cmp.Compare)`, `maps`, `crc64`, `path`, `base64`, `base32`, `hex.Dump`, `math`, `float32`)* | **144,306 B** | 1,581,216 B | **11.0×** | — | — | **100% standalone** (`env -i`) |
| [examples/iterators_and_crypto.go](examples/iterators_and_crypto.go) *(generic types, Go 1.27 range-over-func iterators, `utf16`, `bufio`, `binary`, `sort.Stable`/`Reverse`, `crc32`, FIPS-140 `sha256`/`sha512`, `hmac`, `subtle`)* | **241,366 B** | 1,884,320 B | **7.8×** | — | — | **100% standalone** (`env -i`) |
| [examples/methods_panic_and_csv.go](examples/methods_panic_and_csv.go) *(generic methods, `atomic.Pointer[T]`, method values/exprs, `defer`+`panic`/`recover` unwind, `fmt.Sprintf`/`Errorf`, `csv`, `pem`, `md5`, `sha1`)* | **298,035 B** | 1,908,896 B | **6.4×** | — | — | **100% standalone** (`env -i`) |
| [examples/file_cli_and_verify.go](examples/file_cli_and_verify.go) *(real Linux `os.Create`/`ReadFile`/`Remove`/`Args`/`LookupEnv`, `time.Now`/`Since`/`Sleep`, `crypto/sha256`, inferred 2-state typestate on `sync.Mutex` + custom `Guard`)* | **100,373 B** | 1,859,744 B | **18.5×** | — | — | **100% standalone** (`env -i`) |
| [examples/net_crypto_and_gzip.go](examples/net_crypto_and_gzip.go) *(real Linux TCP `net.Listen`/`Dial`/`Accept`, upstream `net/url` + Go 1.27 `new(expr)`, FIPS-140 AES-256-GCM/CTR, upstream `compress/gzip` + `zlib` + `flate`)* | **984 KB** | 2,750 KB | **2.8×** | — | — | **100% standalone** (`env -i`) |
| [examples/echo_server/](examples/echo_server/main.go) *(concurrent TCP Echo Server with unmodified `golang.org/x/sync/errgroup v0.25.0`, `context.WithCancel`, `go`, `chan`, `select`, `sync.WaitGroup`/`Mutex`, cooperative `epoll` fibers)* | **167.9 KB** | 2,306 KB | **13.7×** | — | — | **20/20 runs EXACT MATCH**, zero GC |

## Quickstart

Requires [FinCore](https://github.com/fincore-lang/fincore) (`finc` v0.52.2+):

```bash
make build
make test

# Compile a multi-file Go package with zero heap guarantee (Linux x86-64)
./bin/zerogo build --no-heap -v -o /tmp/shapes examples/shapes
/tmp/shapes

# Multi-device targets (zero LLVM, zero TinyGo, zero GC!)
./bin/zerogo build --target=wasm32 -v -o /tmp/hello.wasm examples/hello.go
./bin/zerogo build --target=rp2040 --no-heap -v -o /tmp/pico_blink.uf2 examples/rp2040_blink.go
./bin/zerogo build --target=avr --no-heap -v -o /tmp/micro_blink.hex examples/avr_blink.go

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
