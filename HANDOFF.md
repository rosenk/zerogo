# ZeroGo Handoff Document

> **Last updated:** 2026-12-09 (v0.7.0)
> **Repository:** https://github.com/rosenk/zerogo (local: `/home/rossen/dev/zerogo`)
> **Host Compiler:** FinCore `v0.52.2` (`/home/rossen/dev/fincore-lang/finc/bin/finc`, repo: `fincore-lang/fincore`)
> **Target Go Version:** **Go 1.27.5** parity (runtime stdout for valid sound Go; stricter compile-time bug detection than official `go build`)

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

## 2. Current Architecture & What Works Today (v0.7.0)

### Package Map
- `gopool/` — flat-arena string interner, file table, line/col lookup, diagnostics, pure-integer IEEE-754 decimal + **hex float (`0x1.8p+3`, `0x1p-1022`)** literal parser & `F64BitsToF32Bits` (`float.fc`).
- `golex/` — Go lexer with ASI, Unicode escapes (`\uXXXX`/`\UXXXXXXXX`, octal, UTF-8 runes), hex floats (`0x1p127`), and native `//go:build` + `*_GOOS`/`*_GOARCH` evaluator (`buildtags.fc`).
- `goast/` — Go recursive-descent + Pratt parser (`NKFile`, `NKImport`, `NKFuncDecl` with generic type param lists `[T C]`, `NKTypeDecl`, `NKVarDecl`, `NKConstDecl`, `NKTypeStruct` with embedded anonymous fields, `NKTypeIface` with embedded interfaces & `~T | U` union constraints, `NKSwitch` + type switches, `NKLabel`/`NKGoto`/`NKFallthrough`, labeled `break`/`continue`, generic instantiation `fn[T1, T2]`, AST `CloneSubtree` for monomorphization).
- `gotype/` — multi-package Go typechecker (`CheckPackages`), predeclared `error` & `comparable`, `min`/`max`/`copy` builtins, `unsafe.*` intrinsics (incl. `unsafe.Pointer` + `(*T)(x)` pointer casts), variadic `...T`, embedded interface flattening & promoted struct fields/methods, exact method-signature `Implements` matching, compile-time string const concatenation + `1<<64 - 1`, type switches, **closure lifting & capture analysis** (`ClosureInfo`, nested grandparent captures, `NKIndex` generic func values, generic callback argument inference `slices.SortFunc(s, cmp.Compare)`), function-body/named-return scope sharing (`checkBlockStmts`), `*[N]T` auto-deref, and **5-type-parameter Go Generics Monomorphizer** with slice/ptr/map/func constraint inference.
- `gomir/` — complete typed CFG MIR pipeline:
  - `mir.fc` + `lower.fc`: lowers multi-package AST + monomorphized generics + lifted closures (`OpMakeClosure`, `OpCallIndirect`, `OpLoadEnv`) into 3-address MIR basic blocks, unified escape-analyzed cell allocation for captured & address-taken locals (`&local` never aliases a detached copy; Go 1.22+ per-iteration loop variable capture), `copy([]T, []T)` / `copy([]byte, string)`, switch `fallthrough` + `break` inside switch + labeled `break`/`continue`, `*[N]T` auto-deref, pointer-to-value method auto-deref (`ptr.ValMeth()`), zero-copy array/struct `==`/`!=`, 3-value returns, synthetic `_zg_init` (vars + `init()`), variadic packing + `append(b, s...)`, UTF-8 rune-stepping `for range s`, and `unsafe.*` ops.
  - `andersen.fc`: whole-program inclusion-based Andersen points-to fixed-point solver (`ValPts`, `FieldPts`, `GlobPts`, closure env propagation, `BiAppend` slice-element escape, multi-return escape, dynamic interface call-graph discovery, per-call-site devirtualization, 5-tier Variant-B classification).
  - `linear.fc`: path-sensitive CFG linear resource tracker (`ZGO-E001` branch-sensitive leaks, `ZGO-E005` double-close), Andersen alias-aware goroutine data-race detector (`ZGO-E003`), `--no-heap` verifier (`ZGO-E004`), and lint warnings (`ZGO-W001..W004`).
  - `opt.fc`: constant folding, copy propagation, DCE, **whole-program dead-function reachability pruning (`PruneDeadFuncs`, incl. `OpMakeClosure` targets)**, small non-escaping `make([]T, constN)` stack promotion, and automatic `OpMapDel` `Tier2Linear`/`Tier2RC` drop planning.
  - `regalloc.fc`: loop-weighted callee-saved hardware register allocator (`RBX`, `R12`, `R13`, `R14`, `R15`).
- `gostd/` + `std/` + `scripts/pack_std.py` — embedded Go 1.27.5-compatible stdlib (`gostd/std.bin`, 213.6 KB, **40 files across 25 packages**, packed with `//go:build` filtering):
  - **19 Unmodified Upstream Go 1.27 Packages:** `errors` (`errors.go` + `join.go`), `unicode/utf8`, `cmp`, `slices` (`slices.go` + `sort.go` + `zsortordered.go` + `zsortanyfunc.go`), `maps` (`maps.go`), `math` (`unsafe.go`, `bits.go`, `abs.go`, `copysign.go`, `signbit.go`, `const.go`, `nextafter.go`), `math/bits` (`bits.go` + `bits_tables.go` + `bits_errors.go`), `internal/byteorder`, `hash`, `hash/fnv`, `hash/adler32`, `hash/crc64` (`crc64.go`), `container/heap`, `container/list`, `container/ring`, `path` (`path.go` + `match.go`), `encoding/base64` (`base64.go`), `encoding/base32` (`base32.go`), `encoding/hex` (`hex.go`).
  - Plus `internal/bytealg` (+ upstream `lastindexbyte_generic.go`), `strings`, `bytes`, `strconv`, `sort`, `io`, `sync`.
- `gocodegen/`:
  - `mir_x64.fc`: direct MIR → x86-64 backend with hardware regalloc, zero-instruction `OpSymLoad`, fused `cmp+jcc`, **16-byte `{fnPtr, envPtr}` closures & zero-thunk indirect calls (`leaFuncAddr`, `call rax`, `R10` env reg)**, **SSE2 `float32` (`addss`/`subss`/`mulss`/`divss`/`ucomiss`/`cvtss2sd`/`cvtsd2ss`) & `float64`**, **universal 1/2/3-value return ABI (`RAX:RDX:RCX`, `R8:R9:R10`, `RDI:RSI:R11`)**, `copy` builtin, sub-64-bit signed/unsigned narrowing, interface-to-interface `OpTypeAssert`, lazy `_zg_utf8_next`, true package-qualified DWARF/ELF names, automatic `RtBibopFree`/`RtBibopRCDec`, and per-call-site Andersen devirtualization.
  - `x64.fc`, `rt_map.fc`, `rt_bibop.fc` (objects `> 2048 B` delegate to `RtRegionAlloc`), `elf.fc`.
- `main.fc`: CLI (`zerogo build`, `zerogo lint`, `zerogo audit`, `zerogo version`) + `//go:build` directory filter + recursive topological embedded-stdlib loader.

### Verified Metrics (All 12 Unit Tests PASS + All 9 Real Go Examples EXACT MATCH vs Go 1.27)
- `make build && make test`: 12/12 PASS (`golex` ×2, `goast`, `gotype` ×2, `gomir` ×5, `gostd`, `gocodegen`).
- Standalone proof: `cp bin/zerogo /tmp/zg_iso/zerogo && (cd /tmp/zg_iso && env -i ./zerogo build ...)` compiles `examples/closures_and_encoding.go` with zero Go/GCC/files on disk → **100% EXACT MATCH**.
- Compiler binary size: **~900 KB** (includes 213.6 KB of 40 embedded Go stdlib files across 25 packages).
- Output sizes vs `go build -ldflags="-s -w"`:
  - `hello.go`: **1,388 B** (1,103× smaller)
  - `fib.go`: **2,420 B** (633× smaller)
  - `quicksort.go`: **4,778 B** (320× smaller)
  - `examples/shapes/`: **8,627 B** (179× smaller, 0 heap, 0 lint warnings)
  - `examples/bibop_cache.go`: **4,805 B** (318× smaller)
  - `examples/linear_drop.go`: **3,479 B** (441× smaller)
  - `examples/stdlib_demo.go` (8 stdlib packages, with reachability DCE): **36,654 B** vs 1,601,696 B (**43× smaller**, 100% EXACT MATCH)
  - `examples/upstream_stdlib.go` (11 unmodified upstream Go 1.27 packages): **112,924 B** vs 1,573,024 B (**14× smaller**, 100% EXACT MATCH)
  - `examples/closures_and_encoding.go` (closures, `slices.SortFunc(cmp.Compare)`, `maps`, `crc64`, `path`, `base64`, `base32`, `hex.Dump`, `math`, `float32`, hex floats, `fallthrough`): **139,618 B** vs 1,581,216 B (**11.3× smaller**, 100% EXACT MATCH)

---

## 3. Known Gaps & High-Priority Next Steps

### A. Compile & Audit Remaining Real Go 1.27.5 `$GOROOT/src` Packages
**Done in v0.7.0:** Real closures & function values (`{fnPtr, envPtr}`, zero-thunk top-level funcs, nested captures, Go 1.22+ per-iteration loop capture), generic callback inference (`slices.SortFunc(s, cmp.Compare)`), 5-type-param generics (`maps.EqualFunc`), hex float literal value parser + SSE2 `float32`, `copy` builtin, switch `fallthrough`, labeled `break`/`continue`, `*[N]T` auto-deref, `ptr.ValMeth()` auto-deref, zero-copy array/struct `==`, universal 3-value returns, unified cell allocation for `&local`, and 7 more unmodified upstream Go 1.27 packages (`slices/zsortanyfunc.go`, `maps`, `hash/crc64`, `path`, `encoding/base64`, `encoding/base32`, `encoding/hex`, `math`).
**Remaining for larger upstream packages (`bufio`, `encoding/csv`, `encoding/json`, `crypto/sha256`, `unicode`, `strconv`, `strings`, `bytes`, `iter`):**
1. **Generic types (`type Box[T any] struct`)** & **generic methods** (needed by `iter.Seq[V]`, `iter.Seq2[K, V]`, `slices/iter.go`, `maps/iter.go`).
2. **Method values (`obj.Method` as a `func(...)` value)** and **method expressions (`(*T).Method`)**.
3. **Full `fmt.Sprintf` / `fmt.Printf("%f"/"%g"/"%v"/"%q")` runtime formatting** & **`panic`/`recover`**.
4. **Upstream `crypto/sha256`, `crypto/sha512`, `hash/crc32`, `bufio`, `encoding/binary`, `encoding/csv`, `unicode`** (audit & embed directly from `$GOROOT/src`).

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
