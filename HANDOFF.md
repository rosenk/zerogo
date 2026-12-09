# ZeroGo Handoff Document

> **Last updated:** 2026-12-09 (v0.9.0)
> **Repository:** https://github.com/rosenk/zerogo (local: `/home/rossen/dev/zerogo`)
> **Host Compiler:** FinCore `v0.52.2` (`/home/rossen/dev/fincore-lang/finc/bin/finc`, repo: `fincore-lang/fincore`)
> **Target Go Version:** **Go 1.27.5** parity (installed globally via `mise`; runtime stdout for valid sound Go; stricter compile-time bug detection than official `go build`)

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
5. **Stricter Than `go build` (Not Bug Parity!):**
   - **Logically buggy Go** (even if `go build` compiles it) → **compile-time error** (`ZGO-E001..E005`).
   - **Logically valid Go** that forces unnecessary heap/RC/cycle cost → **compile with fallback + emit warning** (`ZGO-W001..W004`), also usable purely as a fast static Go linter (`zerogo lint`) without emitting binaries.
   - **Stdlib bugs:** If compiling official Go 1.27.5 stdlib files reveals real static bugs (resource leaks, races, non-total/OOB issues) in Go's stdlib itself, fix them in our embedded `std/` (BSD-3-Clause permits modifications — see `THIRD_PARTY_LICENSES/GO_LICENSE`) and document every finding!

---

## 2. Current Architecture & What Works Today (v0.9.0)

### Package Map
- `gopool/` — flat-arena string interner, file table, line/col lookup, diagnostics, pure-integer IEEE-754 decimal + **hex float (`0x1.8p+3`, `0x1p-1022`)** literal parser & `F64BitsToF32Bits` (`float.fc`).
- `golex/` — Go lexer with ASI, Unicode escapes (`\uXXXX`/`\UXXXXXXXX`, octal, UTF-8 runes), hex floats (`0x1p127`), and native `//go:build` + `*_GOOS`/`*_GOARCH` evaluator (`buildtags.fc`).
- `goast/` — Go recursive-descent + Pratt parser (`NKFile`, `NKImport`, `NKFuncDecl` & `NKTypeDecl` with generic type param lists `[T C]` disambiguated from array/slice types `[N]T`, generic receiver methods `func (x *Box[T]) ...`, generic struct composite literals `Pair[A, B]{...}`, inferred-length `[...]T{...}` array literals, `NKVarDecl`, `NKConstDecl`, `NKTypeStruct` with embedded anonymous fields, `NKTypeIface` with embedded interfaces & `~T | U` union constraints, `NKSwitch` + type switches, `NKLabel`/`NKGoto`/`NKFallthrough`, labeled `break`/`continue`, generic instantiation `fn[T1, T2]`, AST `CloneSubtree` for monomorphization).
- `gotype/` — multi-package Go typechecker (`CheckPackages`), Pass 2b fixed-point struct/array/named layout resolver, **generic types, aliases, & generic receiver methods** (`MonoTypeInst`, `instantiateGenericTypeMethods`, `Stack[T]`, `sync/atomic.Pointer[T]`, `iter.Seq[V]`, `iter.Seq2[K, V]`), **method values (`obj.M`, `w.Write`) & method expressions (`T.M`, `(*T).M`, `(*Stack[int]).Push`)** (`ClosureInfo.IsMethWrap`), Go 1.23–1.27 range-over-func iterators, embedded-interface method promotion (`sort.Reverse`), qualified package type conversions (`sort.IntSlice(nums)`), `const len("str")`/`len(arr)` folding, inferred-length `[...]T{...}` arrays, `panic(v)` interface flow recording, predeclared `error` & `comparable`, `min`/`max`/`copy` builtins, `unsafe.*` intrinsics, variadic `...T`, closure lifting & nested capture analysis, generic callback inference, function-body/named-return scope sharing, `*[N]T` auto-deref, and 5-type-parameter Go Generics Monomorphizer.
- `gomir/` — complete typed CFG MIR pipeline:
  - `mir.fc` + `lower.fc`: lowers multi-package AST + monomorphized generic functions & methods + lifted closures, range-over-func yield closures, & method-value/expr wrappers (`OpMakeClosure`, `OpCallIndirect`, `OpLoadEnv`), **dynamic 0-arg `OpDefer (Aux=1)` + synthetic `RecoverRetBlk` + `BiPanic`/`BiRecover`**, `crypto/internal/constanttime.boolToUint8` compiler intrinsic, zero-heap `fmt.Print`/`Println`/`Printf` intrinsic bypass alongside real `std/fmt`, unified escape-analyzed cell allocation for captured & address-taken locals, 3-index slices `s[lo:hi:max]`, `[]T(nil)`, 1..8-value returns, `copy`, switch `fallthrough` + labeled `break`/`continue`, `*[N]T` & `ptr.ValMeth()` auto-deref, zero-copy array/struct `==`/`!=`, synthetic `_zg_init`, variadic packing + `append(b, s...)`, UTF-8 rune-stepping `for range s`, and `unsafe.*` ops.
  - `andersen.fc`: whole-program inclusion-based Andersen points-to fixed-point solver (`ValPts`, `FieldPts`, `GlobPts`, closure env & `BiPanic` propagation, `BiAppend` slice-element escape, multi-return escape, dynamic interface call-graph discovery, per-call-site devirtualization, 5-tier Variant-B classification).
  - `linear.fc`: path-sensitive CFG linear resource tracker (`ZGO-E001` branch-sensitive leaks — **caught a real unclosed `io.WriteCloser` early-return leak in official Go 1.27.5 `encoding/pem/pem.go:308`!**, `ZGO-E005` double-close), Andersen alias-aware goroutine data-race detector (`ZGO-E003`), `--no-heap` verifier (`ZGO-E004`), and lint warnings (`ZGO-W001..W004`).
  - `opt.fc`: constant folding, copy propagation, DCE, whole-program dead-function reachability pruning (`PruneDeadFuncs`), small non-escaping `make([]T, constN)` stack promotion, and automatic `OpMapDel` `Tier2Linear`/`Tier2RC` drop planning.
  - `regalloc.fc`: loop-weighted callee-saved hardware register allocator (`RBX`, `R12`, `R13`, `R14`, `R15`).
- `gostd/` + `std/` + `scripts/pack_std.py` — embedded Go 1.27.5-compatible stdlib (`gostd/std.bin`, 413.4 KB, **83 files across 51 packages**, packed with `//go:build` filtering):
  - **35 Upstream Go 1.27.5 Packages:** `errors` (`errors.go` + `join.go`), `unicode/utf8`, `unicode/utf16`, `cmp`, `slices` (`slices.go` + `sort.go` + `zsortordered.go` + `zsortanyfunc.go` + `iter.go`), `maps` (`maps.go` + `iter.go`), `sort` (`sort.go` + `search.go` + `zsortinterface.go` + `zsortfunc.go`), `bufio` (`bufio.go` + `scan.go`), `math` (`unsafe.go`, `bits.go`, `abs.go`, `copysign.go`, `signbit.go`, `const.go`, `nextafter.go`), `math/bits` (`bits.go` + `bits_tables.go` + `bits_errors.go`), `internal/byteorder`, `hash`, `hash/fnv`, `hash/adler32`, `hash/crc32` (`crc32.go` + `crc32_generic.go`), `hash/crc64` (`crc64.go`), `container/heap`, `container/list`, `container/ring`, `path` (`path.go` + `match.go`), `encoding/base64`, `encoding/base32`, `encoding/hex`, `encoding/binary` (`varint.go`), `encoding/csv` (`reader.go` + `writer.go`), `encoding/pem` (`pem.go` — with `[ZGO-E001]` leak fix on line 308), `crypto/md5`, `crypto/sha1`, `crypto/sha256`, `crypto/sha512`, `crypto/subtle`, `crypto/internal/constanttime`, `crypto/internal/fips140/sha256`, `crypto/internal/fips140/sha512`, `crypto/internal/fips140/subtle`, `crypto/internal/fips140deps/byteorder`.
  - Plus `fmt` (lazy-loaded when runtime `Sprintf`/`Errorf`/`Fprintf`/`Stringer` is used), `unicode`, `iter`, `crypto`, `crypto/hmac`, `crypto/internal/boring`, `crypto/internal/fips140`, `crypto/internal/fips140only`, `internal/bytealg` (+ upstream `lastindexbyte_generic.go`), `strings`, `bytes`, `strconv`, `io`, `sync`, `sync/atomic` (with generic `Pointer[T]`).
- `gocodegen/`:
  - `mir_x64.fc`: direct MIR → x86-64 backend with hardware regalloc, zero-instruction `OpSymLoad`, fused `cmp+jcc`, 16-byte `{fnPtr, envPtr}` closures & zero-thunk indirect calls, **synthetic wrapper functions (`AstNode == 0`)**, **runtime LIFO `defer` closure stack + `PanicFrame` unwinding (`RtPanicUnwind`, `BiPanic`, `BiRecover`)**, SSE2 `float32`/`float64`, universal 1..8-value & by-value struct/array return ABI (`BssMultiRetBuf` 8×64 B), multi-word map values, general `OpIfaceBox` & `emitMirIfaceCall` (value-receiver slices/structs + embedded-interface unwrap), `[]rune(s)` / `string([]rune)` UTF-8 conversion + immutable `string([]byte)` copy, `copy` builtin, 3-index `OpSliceExpr`, sub-64-bit narrowing, interface-to-interface `OpTypeAssert`, lazy `_zg_utf8_next` & `_zg_panic_unwind`, true package-qualified DWARF/ELF names, automatic `RtBibopFree`/`RtBibopRCDec`, and per-call-site Andersen devirtualization.
  - `x64.fc`, `rt_map.fc`, `rt_bibop.fc`, `elf.fc`.
- `main.fc`: CLI (`zerogo build`, `zerogo lint`, `zerogo audit`, `zerogo version`) + `//go:build` directory filter + recursive topological embedded-stdlib loader (with `usesRuntimeFmt()` lazy `std/fmt` loading).

### Verified Metrics (All 14 Unit Tests PASS + All 11 Real Go Examples EXACT MATCH vs Go 1.27.5)
- `make build && make test`: 14/14 PASS (`golex` ×2, `goast`, `gotype` ×2, `gomir` ×7, `gostd`, `gocodegen`).
- Standalone proof: `cp bin/zerogo /tmp/zerogo_standalone && (cd /tmp && env -i /tmp/zerogo_standalone build ...)` compiles `examples/methods_panic_and_csv.go` with zero Go/GCC/files on disk → **100% EXACT MATCH**.
- Compiler binary size: **1.26 MB** (includes 413.4 KB of 83 embedded Go 1.27.5 stdlib files across 51 packages).
- Output sizes vs `go build -ldflags="-s -w"` (Go 1.27.5):
  - `hello.go`: **1,388 B** (1,103.8× smaller)
  - `fib.go`: **2,420 B** (633.1× smaller)
  - `quicksort.go`: **4,778 B** (320.6× smaller)
  - `examples/shapes/`: **9,306 B** (166.0× smaller, 0 heap, 0 lint warnings)
  - `examples/bibop_cache.go`: **4,885 B** (313.6× smaller)
  - `examples/linear_drop.go`: **3,479 B** (441.6× smaller)
  - `examples/stdlib_demo.go`: **90,287 B** vs 1,601,696 B (**17.7× smaller**, 100% EXACT MATCH)
  - `examples/upstream_stdlib.go`: **114,506 B** vs 1,573,024 B (**13.7× smaller**, 100% EXACT MATCH)
  - `examples/closures_and_encoding.go`: **144,258 B** vs 1,581,216 B (**11.0× smaller**, 100% EXACT MATCH)
  - `examples/iterators_and_crypto.go`: **241,318 B** vs 1,884,320 B (**7.8× smaller**, 100% EXACT MATCH)
  - `examples/methods_panic_and_csv.go` (generic methods, `atomic.Pointer[T]`, method values/exprs, `defer`+`panic`/`recover`, `fmt.Sprintf`/`Errorf`, `csv`, `pem`, `md5`, `sha1`): **297,987 B** vs 1,908,896 B (**6.4× smaller**, 100% EXACT MATCH)

---

## 3. Known Gaps & High-Priority Next Steps

### A. Compile & Audit Remaining Real Go 1.27.5 `$GOROOT/src` Packages
**Done in v0.9.0:** Generic receiver methods (`Stack[T]`, `sync/atomic.Pointer[T]`), concrete & interface method values (`obj.Method`, `w.Write`), method expressions (`T.M`, `(*T).M`, `(*Stack[int]).Push`), runtime LIFO `defer` closure stack + `PanicFrame` unwinding with `panic(v)` / `recover()` & named return updates, `crypto/internal/constanttime.boolToUint8` intrinsic, `const len("str")`/`len(arr)` folding, immutable `string([]byte)` copy semantics, lazy-loaded runtime `std/fmt` (`Sprintf`, `Sprint`, `Sprintln`, `Errorf`, `Fprintf`, `Fprint`, `Fprintln`, `Stringer`), `std/unicode`, plus 4 more upstream Go 1.27.5 packages (`encoding/csv`, `encoding/pem` — with real `[ZGO-E001]` unclosed `io.WriteCloser` leak fixed at line 308!, `crypto/md5`, `crypto/sha1`).
**Remaining for v0.10.0 / v1.0.0:**
1. **`std/syscall` & `std/os` (`os.Args`, `os.Open`/`Read`/`Write`/`Close`, `os.ReadFile`/`WriteFile`, `os.Exit`, `os.Getenv`)** — real zero-GC Linux CLI programs with compile-time `[ZGO-E001]` file-descriptor leak enforcement!
2. **Upstream `compress/flate`, `compress/zlib`, `compress/gzip`, `net/url`, `crypto/cipher` + `crypto/aes`, `regexp/syntax` / `encoding/json`**.
3. **Full `zerogo lint ./...` with `go.mod` parser** + `ZGO-E006` (mutex lock/unlock path check) + `ZGO-E007` (path-sensitive nil deref).
4. **Goroutines (`go f()`), channels (`chan T`), `select`, and `net.Listen`/`Accept`** for a zero-GC standard Go TCP Echo Server in ~10 KB!

### B. Expand Standalone `zerogo lint` Into a Real-World Go Linter (`zerogo lint ./...`)
- Add `go.mod` parser + recursive `./...` directory walker + graceful handling of unknown external third-party imports so `zerogo lint ./...` runs on arbitrary Go repositories.
- Add new MIR/Andersen checks:
  - `ZGO-E006`: `sync.Mutex` `Lock()` without `Unlock()` on some CFG path / double-`Lock` deadlock.
  - `ZGO-E007`: path-sensitive `nil` pointer dereference.
  - `ZGO-E008`: unbuffered/unconsumed channel & goroutine leak.
  - `ZGO-W005`: unnecessary `string(b)` / `[]byte(s)` allocation inside loops.

### C. Low-Level Zero-GC Stdlib Shims (`os`, `syscall`, `net`, `sync`, `runtime`)
- Add `std/syscall` (raw Linux syscalls), `std/os` (`os.Args`, `os.Open`/`Read`/`Write`/`Close` — naturally checked by `ZGO-E001`!), `std/net` (`net.Listen`/`Accept` → **standard Go TCP Echo server in ~10 KB with 0 GC & `--no-heap`!**).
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
