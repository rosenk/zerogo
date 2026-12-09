# ZeroGo Handoff Document

> **Last updated:** 2026-12-09 (v0.5.0)
> **Repository:** https://github.com/rosenk/zerogo (local: `/home/rossen/dev/zerogo-lang/zerogo`)
> **Host Compiler:** FinCore `v0.52.2` (`/home/rossen/dev/fincore-lang/fincore/bin/finc`, repo: `fincore-lang/fincore`)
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

## 2. Current Architecture & What Works Today (v0.5.0)

### Package Map
- `gopool/` — flat-arena string interner, file table, line/col lookup, diagnostics.
- `golex/` — Go lexer with automatic semicolon insertion (ASI).
- `goast/` — Go recursive-descent + Pratt parser (`NKFile`, `NKImport`, `NKFuncDecl`, `NKTypeDecl`, `NKVarDecl`, `NKConstDecl`, `NKTypeStruct`, `NKTypeIface`, `NKTypeMap`, `NKTypeSlice`, `NKTypeArray`, `NKFuncLit`, `NKTypeAssert`, `NKForRange`, `NKSwitch`, `NKDefer`, `NKGo`, etc.).
- `gotype/` — multi-package Go typechecker (`CheckPackages`), predeclared ordinary `error` interface (`TYError`), package exports (`PkgInfo`/`PkgExport`), type-graph acyclicity (`IsCyclicType`), capability inference (`Pure/Stdio/FS/Net/Exec/Unsafe/Reflect/Time/Concur`), loop BCE (`NodeBoundsProven`), and `[]byte(s)` / `string(b)` conversions.
- `gomir/` — complete typed CFG MIR pipeline:
  - `mir.fc` + `lower.fc`: lowers multi-package AST into 3-address MIR basic blocks + synthetic `_zg_init` for package-level global var initializers (`var ErrUnsupported = New(...)`, `var EOF = errors.New("EOF")`).
  - `andersen.fc`: whole-program inclusion-based Andersen points-to fixed-point solver (`ValPts`, `FieldPts`, `GlobPts`, dynamic interface call-graph discovery, per-call-site devirtualization `NodeDevirtSym`, 5-tier Variant-B classification).
  - `linear.fc`: path-sensitive CFG linear resource tracker (`ZGO-E001` branch-sensitive leaks, `ZGO-E005` double-close), Andersen alias-aware goroutine data-race detector (`ZGO-E003`), `--no-heap` verifier (`ZGO-E004`), and lint warnings (`ZGO-W001..W004`).
  - `opt.fc`: constant folding, copy propagation, DCE, small non-escaping `make([]T, constN)` stack promotion, and automatic `OpMapDel` `Tier2Linear`/`Tier2RC` drop planning.
  - `regalloc.fc`: loop-weighted callee-saved hardware register allocator (`RBX`, `R12`, `R13`, `R14`, `R15`).
- `gostd/` + `std/` + `scripts/pack_std.py` — embedded Go 1.27.5-compatible stdlib (`gostd/std.bin`, 15.8 KB, packed into `.rodata` via FinCore `embedBytes`):
  - Currently embedded & verified: `errors` (official Go 1.27 `errors/errors.go`), `internal/bytealg`, `math/bits`, `strings`, `bytes`, `strconv` (incl. `*NumError`), `sort`, `io`.
- `gocodegen/`:
  - `mir_x64.fc`: direct MIR → x86-64 backend with hardware regalloc, zero-instruction `OpSymLoad`, fused `cmp+jcc` and `add reg, imm`, 2-value `(T, error)` register return ABI (`RAX, RDX, RCX`), true package-qualified DWARF/ELF names (`errors.New`, `strings.Contains`, `main.main`), automatic `RtBibopFree`/`RtBibopRCDec` on `OpMapDel`, and per-call-site Andersen devirtualization.
  - `x64.fc`: x86-64 encoders, `_start` + `_zg_init` + core runtime (`_zg_str_cmp`, `_zg_str_concat`, `_zg_region_alloc` with `rep stosq`, compile-time `fmt.Println`/`Print`/`Printf`).
  - `rt_map.fc`: zero-GC open-addressing hash map (`map[int]V`, `map[string]V`) with auto 2× grow/rehash and full System V callee-saved register preservation (`R12`/`R13`).
  - `rt_bibop.fc`: 16 KiB aligned BiBOP slab allocator (`page = ptr & ~0x3FFF`) with 1,024 B header + `rc[960]` for O(1) interior-pointer RC and 0-RC `RtBibopFree`.
  - `elf.fc`: direct static Linux ELF64 + DWARF v4 linker (verified with GDB).
- `main.fc`: CLI (`zerogo build`, `zerogo lint`, `zerogo audit`, `zerogo version`) + recursive topological embedded-stdlib loader.

### Verified Metrics (All 9 Unit Tests PASS + All 7 Real Go Examples EXACT MATCH vs Go 1.27)
- `make build && make test`: 9/9 PASS (`golex`, `goast`, `gotype` ×2, `gomir` ×3, `gostd`, `gocodegen`).
- Standalone proof: `cp bin/zerogo /tmp/zerogo && (cd /tmp && env -i PATH=/usr/bin:/bin /tmp/zerogo build ...)` compiles all 8 embedded stdlib packages + user code with zero Go/GCC/files on disk.
- Compiler binary size: **557 KB** (includes embedded `std.bin`).
- Output sizes vs `go build -ldflags="-s -w"`:
  - `hello.go`: **1,276 B** (1,200× smaller)
  - `fib.go`: **2,372 B** (647× smaller, 5.1× faster)
  - `quicksort.go`: **4,666 B** (328× smaller, 5.6× faster)
  - `examples/shapes/`: **8,639 B** (178× smaller, 0 heap, 0 lint warnings)
  - `examples/bibop_cache.go`: **4,693 B** (327× smaller, 4.4× faster)
  - `examples/linear_drop.go` (100k map insert+delete): **3,351 B** (458× smaller, **1.69× faster**, **264 KB RSS vs 3,672 KB**)
  - `examples/stdlib_demo.go` (8 stdlib packages): **42,630 B** vs 1,601,696 B (**37× smaller**, 100% EXACT MATCH)

---

## 3. Known Gaps & High-Priority Next Steps

### A. Compile & Audit Real Go 1.27.5 `$GOROOT/src` Packages Directly (Bug-Hunting Mission!)
Go 1.27.4 source is on this machine at `/home/rossen/.local/share/mise/installs/go/1.27.4/src` (target 1.27.5 parity). To ingest unmodified upstream stdlib packages (and hunt for real static bugs in Go's stdlib!):
1. **Build-tag evaluator (`//go:build`)** in `main.fc` / `scripts/pack_std.py`: evaluate `linux`, `amd64`, `unix`, `purego`, `!gc`, etc., so we can pull upstream `purego` files cleanly.
2. **Missing Go language features needed by upstream stdlib:**
   - **Variadic parameters (`...T`) & slice spreading (`fn(s...)`)** (needed by `fmt`, `errors.Join`, `bytes`, `strings`).
   - **Type switches (`switch v := x.(type) { case T: ... }`)** (needed by `errors/wrap.go`, `fmt`, `encoding/json`).
   - **Named return values + naked `return`** (widely used across `strconv`, `bufio`, `io`, `net`).
   - **Go generics (`[T comparable]`, `[S ~[]E, E cmp.Ordered]`) with monomorphization** (needed by Go 1.27's `cmp`, `slices`, `maps`, `errors.AsType`, `sort`).
   - **Embedded struct fields & promoted methods** (e.g. `type reverse struct { Interface }` in `sort/sort.go`, `io.ReadWriter`).
   - **Floating-point (`float32`/`float64` SSE2 instructions)** (needed by `math`, `strconv.FormatFloat`, `sort.Float64s`).
   - **Real closures with capture environments** & **function values (`var fn func(int) int`)** (needed by `sort.Search`, `strings.IndexFunc`, `strings.Map`).
   - **`init()` functions** (in addition to package-level `var` initializers, already working in `_zg_init`).
   - **Dead-code / dead-function elimination (DCE at package level):** currently all functions in imported stdlib packages are emitted (`stdlib_demo` is 42 KB because unused `sort`/`strings`/`bytes` functions are emitted). Reachability pruning from `main.main` + `_zg_init` will shrink `stdlib_demo` from ~42 KB down to ~8–12 KB!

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
