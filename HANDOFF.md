# ZeroGo Handoff Document

> **Last updated:** 2026-12-09 (v0.10.0)
> **Repository:** https://github.com/rosenk/zerogo (local: `/home/rossen/dev/zerogo`)
> **Host Compiler:** FinCore `v0.52.2` (`/home/rossen/dev/fincore-lang/finc/bin/finc`, repo: `fincore-lang/fincore`)
> **Target Go Version:** **Go 1.27.5** parity (installed globally via `mise`; runtime stdout for valid sound Go; stricter compile-time bug detection than official `go build` derived from general compiler principles — zero hardcoded type/method names)

---

## 1. Core Design Philosophy & User Rules

Always preserve these non-negotiable principles from the project owner:

1. **Fix FinCore First, Never Work Around It:** ZeroGo is written in FinCore to stress-test FinCore on a real compiler. If you encounter any FinCore compiler/stdlib bug or missing capability, fix FinCore (`/home/rossen/dev/fincore-lang/fincore`) first, test with `make lint && make bootstrap`, commit/tag/push FinCore, and then continue in ZeroGo.
2. **100% Standard Go Syntax (Zero Extra Syntax):** Never add custom keywords or annotations to Go. Target **Go 1.27.5** semantics and stdlib APIs.
3. **Standalone Single Executable:** `bin/zerogo` must be a single self-contained native binary (~544 KB currently) that requires **zero installed Go, zero GCC/LLVM/as/ld, and zero external stdlib files on disk** (stdlib is embedded via `embedBytes("std.bin")` in `gostd/`).
4. **Zero Tracing GC — 5-Tier Static Memory Engine (Variant B):**
   - **Tier 0 (`Stack`):** non-escaping allocations & small constant `make([]T, N)` (0 heap, 0 RC).
   - **Tier 1 (`Scoped Bump Region`):** LIFO/temporary allocations reclaimed in O(1) (3 instructions on return; `rep stosq` zeroed).
   - **Tier 2 (`Inferred Linear, 0-RC`):** uniquely owned non-LIFO allocations on 16 KiB BiBOP slabs with **zero RC operations** and automatic `RtBibopFree` on `delete(m, k)`.
   - **Tier 2 (`BiBOP-RC Fallback`):** shared/aliased non-LIFO acyclic allocations — automatic fallback ONLY for logically valid shared Go code; emits actionable lint warning (`ZGO-W001`/`ZGO-W003`).
   - **Tier 3 (`Cycle ORC`):** escaping cyclic types detected statically via type-graph SCC (`ZGO-W004`).
   - **`--no-heap` Flag:** rejects all non-LIFO heap allocations (`ZGO-E004`) for FinCore-grade zero-heap determinism.
5. **Stricter Than `go build` From Deep Principles (Not Bug Parity & Zero Hardcoded Special Cases!):**
   - **Logically buggy Go** (even if `go build` compiles it) → **compile-time error** (`ZGO-E001..E009`) derived from general compiler principles (inferred 2-state linear typestate, Cooper-Harvey-Kennedy CFG natural-loop progress, call-graph SCC termination, path-sensitive value/nullness abstract interpretation, Andersen escape/ownership).
   - **Logically valid Go** that forces unnecessary heap/RC/cycle cost or contains dead/redundant operations → **compile with fallback + emit warning** (`ZGO-W001..W007`), also usable purely as a fast static Go linter (`zerogo lint ./...`) without emitting binaries.
   - **Stdlib bugs:** If compiling official Go 1.27.5 stdlib files reveals real static bugs (resource leaks, races, non-total/OOB issues) in Go's stdlib itself, fix them in our embedded `std/` (BSD-3-Clause permits modifications — see `THIRD_PARTY_LICENSES/GO_LICENSE`) and document every finding!

---

## 2. Current Architecture & What Works Today (v0.10.0)

### Package Map
- `gopool/` — flat-arena string interner, file table, line/col lookup, diagnostics, pure-integer IEEE-754 decimal + **hex float (`0x1.8p+3`, `0x1p-1022`)** literal parser & `F64BitsToF32Bits` (`float.fc`).
- `golex/` — Go lexer with ASI, Unicode escapes (`\uXXXX`/`\UXXXXXXXX`, octal, UTF-8 runes), hex floats (`0x1p127`), and native `//go:build` + `*_GOOS`/`*_GOARCH` evaluator (`buildtags.fc`).
- `goast/` — Go recursive-descent + Pratt parser (`NKFile`, `NKImport`, `NKFuncDecl` & `NKTypeDecl` with generic type param lists `[T C]` disambiguated from array/slice types `[N]T`, generic receiver methods `func (x *Box[T]) ...`, generic struct composite literals `Pair[A, B]{...}`, inferred-length `[...]T{...}` array literals, `NKVarDecl`, `NKConstDecl`, `NKTypeStruct` with embedded anonymous fields, `NKTypeIface` with embedded interfaces & `~T | U` union constraints, `NKSwitch` + type switches, `NKLabel`/`NKGoto`/`NKFallthrough`, labeled `break`/`continue`, generic instantiation `fn[T1, T2]`, AST `CloneSubtree` for monomorphization).
- `gotype/` — multi-package Go typechecker (`CheckPackages`), Pass 2b fixed-point struct/array/named layout resolver, **generic types, aliases, & generic receiver methods** (`MonoTypeInst`, `instantiateGenericTypeMethods`, `Stack[T]`, `sync/atomic.Pointer[T]`, `iter.Seq[V]`, `iter.Seq2[K, V]`), **method values (`obj.M`, `w.Write`) & method expressions (`T.M`, `(*T).M`, `(*Stack[int]).Push`)** (`ClosureInfo.IsMethWrap`), Go 1.23–1.27 range-over-func iterators, embedded-interface method promotion (`sort.Reverse`), qualified package type conversions (`sort.IntSlice(nums)`), `const len("str")`/`len(arr)` folding, inferred-length `[...]T{...}` arrays, `panic(v)` interface flow recording, predeclared `error` & `comparable`, `min`/`max`/`copy` builtins, `unsafe.*` intrinsics, variadic `...T`, closure lifting & nested capture analysis, generic callback inference, function-body/named-return scope sharing, `*[N]T` auto-deref, and 5-type-parameter Go Generics Monomorphizer.
- `gomir/` — complete typed CFG MIR pipeline:
  - `mir.fc` + `lower.fc`: lowers multi-package AST + monomorphized generic functions & methods + lifted closures, range-over-func yield closures, & method-value/expr wrappers (`OpMakeClosure`, `OpCallIndirect`, `OpLoadEnv`), **raw Linux x86-64 `OpSyscall` (`Aux=0..3`)**, dynamic 0-arg `OpDefer (Aux=1)` + synthetic `RecoverRetBlk` + `BiPanic`/`BiRecover`, `crypto/internal/constanttime.boolToUint8` intrinsic, zero-heap `fmt.Print`/`Println`/`Printf` intrinsic bypass alongside real `std/fmt`, unified escape-analyzed cell allocation for captured & address-taken locals, 3-index slices `s[lo:hi:max]`, `[]T(nil)`, 1..8-value returns, `copy`, switch `fallthrough` + labeled `break`/`continue`, `*[N]T` & `ptr.ValMeth()` auto-deref, zero-copy array/struct `==`/`!=`, synthetic `_zg_init`, variadic packing + `append(b, s...)`, UTF-8 rune-stepping `for range s`, and `unsafe.*` ops.
  - `andersen.fc`: whole-program inclusion-based Andersen points-to fixed-point solver (`ValPts`, `FieldPts`, `GlobPts`, closure env & `BiPanic` propagation, `BiAppend` slice-element escape, multi-return escape, dynamic interface call-graph discovery, per-call-site devirtualization, 5-tier Variant-B classification).
  - `linear.fc`: path-sensitive CFG linear resource tracker with Go `(T, error)` tuple edge refinement (`ZGO-E001` branch-sensitive leaks — **caught a real unclosed `io.WriteCloser` early-return leak in official Go 1.27.5 `encoding/pem/pem.go:308`!**, `ZGO-E005` double-close), Andersen alias-aware goroutine data-race detector (`ZGO-E003`), `--no-heap` verifier (`ZGO-E004`), and lint warnings (`ZGO-W001..W004`).
  - `verify.fc`: **Deep Principle-Based Static Verification Engine (ZERO hardcoded type/method names!):**
    1. **Inferred 2-State Linear Typestate Protocol (`ZGO-E001`, `ZGO-E005`):** infers complementary `(Acquire, Release)` method pairs directly from MIR field-state transitions (`r.f = nonzero` / `r.f = 0`) on ANY Go struct type (works automatically on `sync.Mutex` AND arbitrary user-defined guards/locks).
    2. **CFG & Call-Graph Progress / Termination (`ZGO-E006`, `ZGO-E007`):** Cooper-Harvey-Kennedy dominance-based natural-loop analyzer catches guaranteed non-terminating loops (`for {}` and loop-invariant local conditions), plus call-graph fixed-point detection of unconditional direct & mutual infinite recursion.
    3. **Path-Sensitive Value & Nullness Abstract Interpretation (`ZGO-E008`, `ZGO-E009`, `ZGO-W006`, `ZGO-W007`):** branch-refined lattice catches guaranteed integer division/modulo by zero, guaranteed nil pointer dereferences, unreachable code, and redundant self-operations (preserving float NaN `f != f`).
  - `opt.fc`: constant folding, copy propagation, DCE, whole-program dead-function reachability pruning (`PruneDeadFuncs`), small non-escaping `make([]T, constN)` stack promotion, and automatic `OpMapDel` `Tier2Linear`/`Tier2RC` drop planning.
  - `regalloc.fc`: loop-weighted callee-saved hardware register allocator (`RBX`, `R12`, `R13`, `R14`, `R15`).
- `gostd/` + `std/` + `scripts/pack_std.py` — embedded Go 1.27.5-compatible stdlib (`gostd/std.bin`, 427.1 KB, **86 files across 54 packages**, packed with `//go:build` filtering):
  - **35 Upstream Go 1.27.5 Packages:** `errors` (`errors.go` + `join.go`), `unicode/utf8`, `unicode/utf16`, `cmp`, `slices` (`slices.go` + `sort.go` + `zsortordered.go` + `zsortanyfunc.go` + `iter.go`), `maps` (`maps.go` + `iter.go`), `sort` (`sort.go` + `search.go` + `zsortinterface.go` + `zsortfunc.go`), `bufio` (`bufio.go` + `scan.go`), `math` (`unsafe.go`, `bits.go`, `abs.go`, `copysign.go`, `signbit.go`, `const.go`, `nextafter.go`), `math/bits` (`bits.go` + `bits_tables.go` + `bits_errors.go`), `internal/byteorder`, `hash`, `hash/fnv`, `hash/adler32`, `hash/crc32` (`crc32.go` + `crc32_generic.go`), `hash/crc64` (`crc64.go`), `container/heap`, `container/list`, `container/ring`, `path` (`path.go` + `match.go`), `encoding/base64`, `encoding/base32`, `encoding/hex`, `encoding/binary` (`varint.go`), `encoding/csv` (`reader.go` + `writer.go`), `encoding/pem` (`pem.go` — with `[ZGO-E001]` leak fix on line 308), `crypto/md5`, `crypto/sha1`, `crypto/sha256`, `crypto/sha512`, `crypto/subtle`, `crypto/internal/constanttime`, `crypto/internal/fips140/sha256`, `crypto/internal/fips140/sha512`, `crypto/internal/fips140/subtle`, `crypto/internal/fips140deps/byteorder`.
  - Plus **pure Linux-syscall `syscall`, `os`, `time`**, and `fmt` (lazy-loaded), `unicode`, `iter`, `crypto`, `crypto/hmac`, `crypto/internal/boring`, `crypto/internal/fips140`, `crypto/internal/fips140only`, `internal/bytealg` (+ upstream `lastindexbyte_generic.go`), `strings`, `bytes`, `strconv`, `io`, `sync`, `sync/atomic` (with generic `Pointer[T]`).
- `gocodegen/`:
  - `mir_x64.fc`: direct MIR → x86-64 backend with hardware regalloc, zero-instruction `OpSymLoad`, fused `cmp+jcc`, 16-byte `{fnPtr, envPtr}` closures & zero-thunk indirect calls, `OpSyscall` (`syscall` + `argc`/`argv`/`envp` + `cstrAt` + `slicePtr`), synthetic wrapper functions, runtime LIFO `defer` closure stack + `PanicFrame` unwinding (`RtPanicUnwind`, `BiPanic`, `BiRecover`), SSE2 `float32`/`float64`, universal 1..8-value & by-value struct/array return ABI (`BssMultiRetBuf` 8×64 B), multi-word map values, general `OpIfaceBox` & `emitMirIfaceCall`, `[]rune(s)` / `string([]rune)` UTF-8 conversion + immutable `string([]byte)` copy, `copy` builtin, 3-index `OpSliceExpr`, sub-64-bit narrowing, interface-to-interface `OpTypeAssert`, lazy `_zg_utf8_next` & `_zg_panic_unwind`, true package-qualified DWARF/ELF names, automatic `RtBibopFree`/`RtBibopRCDec`, and per-call-site Andersen devirtualization.
  - `x64.fc` (captures Linux `_start` `argc`/`argv`/`envp` into `BssArgc`/`BssArgv`/`BssEnvp`), `rt_map.fc`, `rt_bibop.fc`, `elf.fc`.
- `main.fc` + `gomod.fc`: CLI (`zerogo build`, `zerogo lint [./...]`, `zerogo audit`, `zerogo version`) + `go.mod` parser (`module`, `require`, `replace`) + `vendor/` / `$GOMODCACHE` / local-module resolver + recursive `./...` directory walker + `//go:build` directory filter + recursive topological embedded-stdlib loader.

### Verified Metrics (All 15 Unit Tests PASS + All 12 Real Go Examples EXACT MATCH vs Go 1.27.5)
- `make build && make test`: 15/15 PASS (`golex` ×2, `goast`, `gotype` ×2, `gomir` ×8 incl. `TestDeepPrincipleVerification`, `gostd`, `gocodegen`).
- Standalone proof: `cp bin/zerogo /tmp/zerogo_standalone && env -i /tmp/zerogo_standalone build --no-heap ...` compiles with zero Go/GCC/files on disk → **100% EXACT MATCH**.
- Compiler binary size: **1.38 MB** (includes 427.1 KB of 86 embedded Go 1.27.5 stdlib files across 54 packages).
- Output sizes vs `go build -ldflags="-s -w"` (Go 1.27.5):
  - `hello.go`: **1,420 B** (1,078.9× smaller)
  - `fib.go`: **2,468 B** (620.8× smaller)
  - `quicksort.go`: **4,826 B** (317.5× smaller)
  - `examples/shapes/`: **9,338 B** (165.4× smaller, 0 heap, 0 lint warnings)
  - `examples/bibop_cache.go`: **4,933 B** (310.6× smaller)
  - `examples/linear_drop.go`: **3,527 B** (435.5× smaller)
  - `examples/stdlib_demo.go`: **90,319 B** vs 1,601,696 B (**17.7× smaller**, 100% EXACT MATCH)
  - `examples/upstream_stdlib.go`: **114,554 B** vs 1,573,024 B (**13.7× smaller**, 100% EXACT MATCH)
  - `examples/closures_and_encoding.go`: **144,306 B** vs 1,581,216 B (**11.0× smaller**, 100% EXACT MATCH)
  - `examples/iterators_and_crypto.go`: **241,366 B** vs 1,884,320 B (**7.8× smaller**, 100% EXACT MATCH)
  - `examples/methods_panic_and_csv.go`: **298,035 B** vs 1,908,896 B (**6.4× smaller**, 100% EXACT MATCH)
  - `examples/file_cli_and_verify.go` (real Linux `os.Create`/`ReadFile`/`Remove`/`Args`/`LookupEnv`, `time.Now`/`Since`/`Sleep`, `crypto/sha256`, inferred 2-state typestate on `sync.Mutex` + custom `Guard`): **100,373 B** vs 1,859,744 B (**18.5× smaller**, 100% EXACT MATCH)

---

## 3. Known Gaps & High-Priority Next Steps

### A. Next Milestones (`v0.11.0` → `v1.0.0`)
**Done in v0.10.0:** Deep principle-based static verifier (`gomir/verify.fc` — inferred 2-state linear typestate `[ZGO-E001]`/`[ZGO-E005]` with zero hardcoded type names, Cooper-Harvey-Kennedy CFG loop progress `[ZGO-E006]`, call-graph termination `[ZGO-E007]`, path-sensitive value/nullness lattice `[ZGO-E008]`/`[ZGO-E009]`/`[ZGO-W006]`/`[ZGO-W007]`, plus Go `(T, error)` tuple edge refinement), raw Linux x86-64 `OpSyscall` + `_start` `argc`/`argv`/`envp` capture, `std/syscall`, `std/os`, `std/time`, `go.mod` parser + `vendor/`/`$GOMODCACHE` resolver + recursive `zerogo lint ./...`.
**Remaining for v0.11.0 / v1.0.0:**
1. **`v0.11.0` — Real Networking & More Upstream Go 1.27.5 Packages:** `std/net` (TCP sockets via `SYS_socket`/`SYS_bind`/`SYS_listen`/`SYS_accept4`/`SYS_connect`), `compress/flate` + `compress/zlib` + `compress/gzip`, `net/url`, `crypto/cipher` + `crypto/aes`.
2. **`v0.12.0` — Zero-GC Concurrency Runtime & `encoding/json`:** Linux `clone()`/`futex` OS-thread goroutines + bounded lock-free/futex `chan T` + `select` + channel/goroutine leak static check, plus compile-time-verified `encoding/json` (typed structs without GC).
3. **`v1.0.0` — Full Self-Check, Tier-3 Local ORC, & Benchmarks:** complete `zerogo lint ./...` against real-world Go repos, Tier-3 local ORC cycle collector runtime, and full benchmark suite vs Go 1.27.5.
- Add lazy stdlib source materialization into `~/.cache/zerogo/std/<ver>/` under `-g` (matching FinCore `v0.52.1`) so GDB TUI `Ctrl-x a` shows Go stdlib source lines cleanly.

### D. Concrete Target Milestone: Real Go TCP Echo Server with `golang.org/x/sync/errgroup`
Verified by compiling a real `net` + `context` + `io` + `errgroup` TCP echo server against `zerogo v0.5.0`. Exact remaining blockers by layer:
1. **Parser (`goast/parse.fc`):**
   - `select { case <-ctx.Done(): ... default: ... }` (`parseSelect` missing in `parseStmtInto`).
   - Embedded interfaces (`type Conn interface { io.Reader; io.Writer; io.Closer }`) — `TokInterface` currently expects `Method(` and loops when seeing `pkg.Iface` (`.` not consumed).
2. **Typechecker (`gotype/check.fc`, `gotype/types.fc`):**
   - **Bug found by probe:** 2-value `NKShortDecl` on an **interface method** (`n, err := conn.Read(buf)`, `_, werr := conn.Write(...)`) fails to resolve the 2nd return type (`error` falls back to `int`, triggering false `type does not implement interface` on `return err`). Fix: inspect `calleeTy := c.env.NodeType[call.A]` in `NKShortDecl` when `NodeSym[call.A] == 0`.
   - Embedded interface method flattening in `LookupIfaceMethod`.
   - Calling function-typed variables (`f()` where `f func() error`) and typing closure literals passed as args.
3. **Module Loader & Stdlib (`main.fc`, `std/`):**
   - `go.mod` parser + `vendor/` / `$GOMODCACHE` loader for third-party modules like `golang.org/x/sync/errgroup`.
   - New embedded low-level stdlib packages: `syscall` (raw Linux syscalls), `net` (`Listen`/`Accept`/`Conn`), `context` (`Context`/`Background`/`WithCancel`/`Done`/`Err`), `sync` (`Mutex`/`WaitGroup`/`Once`), and `sync/atomic`.
4. **MIR, Codegen & Runtime (`gomir/`, `gocodegen/`):**
   - Closures with capture environments (`{fnPtr, envPtr}`) + indirect calls (`call reg`).
   - Real `go f()` goroutines + M:N `FiberScope` scheduler + `epoll` netpoller (port from FinCore runtime; currently `go` blocks are only analyzed statically by `ZGO-E003` and skipped in `mir_x64.fc`).
   - Channels (`make(chan T)`, `<-ch`, `ch <- v`, `close(ch)`) and `select`.
   - Atomic & `futex` runtime primitives (`lock cmpxchg`, `SYS_futex`) for `sync.Mutex`, `WaitGroup`, `Once`, and `errgroup.Group`.

### E. Backend Speed & Codegen Polish
- Extend `mir_x64.fc` register allocation beyond locals to **temporary MIR values** (`R10`, `R11`, `R8`, `R9` live-interval linear scan) + small function inlining (`Area()`, `Points()`, `isASCIIWhitespace()`) to beat `go build` on `examples/shapes` as well (currently 12.3 ms vs 7.2 ms on 50k iterations; already faster on `fib`, `quicksort`, `bibop_cache`, and `linear_drop`).
- Complete automatic `OpDrop`/`OpRCInc`/`OpRCDec` emission on local variable overwrites and scope exits (currently live on `OpMapDel` + `OpAlloc`).
- Watch out for `MirGenCtx.valOff[1024]` if a single huge Go stdlib function exceeds 1,024 MIR values — bump or make dynamic/larger (`4096`) when ingesting larger upstream files like `encoding/json`.

---

## 4. Quick Commands for Next Agent

```bash
cd /home/rossen/dev/zerogo-lang/zerogo
make build              # packs gostd/std.bin + builds standalone bin/zerogo
make test               # runs all 9 FinCore unit tests across 6 packages
./bin/zerogo build --no-heap -v -o /tmp/shapes examples/shapes
./bin/zerogo lint examples/bibop_cache.go
./bin/zerogo audit examples/stdlib_demo.go
gh run list --repo rosenk/zerogo --limit 5
```

Related FinCore repo: `/home/rossen/dev/fincore-lang/fincore` (`make lint && make bootstrap` to validate any FinCore compiler fix).
