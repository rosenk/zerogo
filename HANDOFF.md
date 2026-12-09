# ZeroGo Handoff Document

> **Last updated:** 2026-12-09 (v0.11.0)
> **Repository:** https://github.com/rosenk/zerogo (local: `/home/rossen/dev/zerogo`)
> **Host Compiler:** FinCore `v0.52.2` (`/home/rossen/dev/fincore-lang/finc/bin/finc`, repo: `fincore-lang/fincore`)
> **Target Go Version:** **Go 1.27.5** parity (installed globally via `mise`; runtime stdout for valid sound Go; stricter compile-time bug detection than official `go build` derived from general compiler principles — zero hardcoded type/method names; multi-device zero-GC/zero-LLVM target roadmap to take on TinyGo!)

---

## 1. Core Design Philosophy & User Rules

Always preserve these non-negotiable principles from the project owner:

1. **Fix FinCore First, Never Work Around It:** ZeroGo is written in FinCore to stress-test FinCore on a real compiler. If you encounter any FinCore compiler/stdlib bug or missing capability, fix FinCore (`/home/rossen/dev/fincore-lang/fincore`) first, test with `make lint && make bootstrap`, commit/tag/push FinCore, and then continue in ZeroGo.
2. **100% Standard Go Syntax (Zero Extra Syntax):** Never add custom keywords or annotations to Go. Target **Go 1.27.5** semantics and stdlib APIs.
3. **Standalone Single Executable:** `bin/zerogo` must be a single self-contained native binary (~1.75 MB currently, embedding 777 KB of Go 1.27.5 stdlib) that requires **zero installed Go, zero GCC/LLVM/as/ld, and zero external stdlib files on disk** (stdlib is embedded via `embedBytes("std.bin")` in `gostd/`).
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

## 2. Current Architecture & What Works Today (v0.11.0)

### Package Map
- `gopool/` — flat-arena string interner, file table, line/col lookup, diagnostics, pure-integer IEEE-754 decimal + **hex float (`0x1.8p+3`, `0x1p-1022`)** literal parser & `F64BitsToF32Bits` (`float.fc`).
- `golex/` — Go lexer with ASI, Unicode escapes (`\uXXXX`/`\UXXXXXXXX`, octal, UTF-8 runes), hex floats (`0x1p127`), and native `//go:build` + `*_GOOS`/`*_GOARCH` evaluator (`buildtags.fc`).
- `goast/` — Go recursive-descent + Pratt parser (`NKFile`, `NKImport`, `NKFuncDecl` & `NKTypeDecl` with generic type param lists `[T C]`, generic receiver methods, generic struct composite literals, inferred-length `[...]T{...}` array literals, **Go 1.26/1.27 `new(T | expr)`**, 64-expression `case` lists, `NKVarDecl`, `NKConstDecl`, `NKTypeStruct`, `NKTypeIface`, `NKSwitch` + type switches, `NKLabel`/`NKGoto`/`NKFallthrough`, labeled `break`/`continue`, generic instantiation, AST `CloneSubtree`).
- `gotype/` — multi-package Go typechecker (`CheckPackages`), Pass 1b cross-file package-level constant resolution (`compress/flate`), Pass 2b fixed-point struct/array/named layout resolver, **Go 1.26/1.27 `new(expr)`**, **Go 1.17+ `(*[N]T)(slice)` & `(*[N]T)[:]` / `len(*[N]T)`**, generic types/aliases/methods, method values & expressions, Go 1.23–1.27 range-over-func iterators, embedded-interface method promotion, qualified package type conversions, `const len("str")`/`len(arr)` folding, inferred-length `[...]T{...}` arrays, `panic(v)` interface flow recording, predeclared `error` & `comparable`, `min`/`max`/`copy` builtins, `unsafe.*` intrinsics, variadic `...T`, closure lifting & nested capture analysis, generic callback inference, `*[N]T` auto-deref, and 5-type-parameter Go Generics Monomorphizer.
- `gomir/` — complete typed CFG MIR pipeline (131K insts / 98K vals / 16K blocks / 2K funcs):
  - `mir.fc` + `lower.fc`: lowers multi-package AST + monomorphized generic functions & methods + lifted closures, range-over-func yield closures, & method-value/expr wrappers, raw Linux x86-64 `OpSyscall`, **Go 1.26/1.27 `new(expr)`**, **string `+=` (`OpStrConcat`)**, **forwarding multi-return interface boxing**, dynamic 0-arg `OpDefer (Aux=1)` + synthetic `RecoverRetBlk` + `BiPanic`/`BiRecover`, `crypto/internal/constanttime.boolToUint8` intrinsic, zero-heap `fmt.Print`/`Println`/`Printf`, 3-index slices, 1..8-value returns, `copy`, switch `fallthrough`, `*[N]T`, synthetic `_zg_init`, variadic packing + `append(b, s...)`, UTF-8 rune-stepping `for range s`, and `unsafe.*` ops.
  - `andersen.fc`: whole-program inclusion-based Andersen points-to fixed-point solver (per-call-site devirtualization + 5-tier Variant-B classification).
  - `linear.fc`: **Principle-Based Linear Resource Inference (`inferLinearResources`, ZERO hardcoded `"Close"` method or type names!)** deriving must-release linear resources from OS `SYS_CLOSE`/`SYS_MUNMAP`/`SYS_SHMDT` call-graph fixed point, 1-way monotonic terminal states, buffered-flush finalizers, and compositional wrapper/interface propagation + path-sensitive CFG tracker with Go `(T, error)`, `(res, ok)` comma-ok, struct-field borrow, and constructor-failure edge refinement (`ZGO-E001`, `ZGO-E005`), alias-aware goroutine data-race detector (`ZGO-E003`), `--no-heap` verifier (`ZGO-E004`), and lint warnings (`ZGO-W001..W004`).
  - `verify.fc`: **Deep Principle-Based Static Verification Engine (ZERO hardcoded type/method names!)** — inferred 2-state linear typestate (`ZGO-E001`/`E005`), Cooper-Harvey-Kennedy dominance CFG loop progress (`ZGO-E006`), call-graph termination (`ZGO-E007`), and path-sensitive value/nullness abstract interpretation (`ZGO-E008`/`E009`/`W006`/`W007`).
  - `opt.fc`: constant folding, copy propagation, DCE (scratch buffers in `Program` BSS arena for <4 KiB stack!), whole-program dead-function pruning (`PruneDeadFuncs`), small non-escaping `make([]T, constN)` stack promotion, and automatic `OpMapDel` drop planning.
  - `regalloc.fc`: loop-weighted callee-saved hardware register allocator (`RBX`, `R12`, `R13`, `R14`, `R15`).
- `gostd/` + `std/` + `scripts/pack_std.py` — embedded Go 1.27.5-compatible stdlib (`gostd/std.bin`, 776.9 KB, **139 files across 66 packages**, packed with `//go:build` filtering):
  - **44 Upstream Go 1.27.5 Packages:** `errors` (`errors.go` + `join.go`), `unicode/utf8`, `unicode/utf16`, `cmp`, `slices`, `maps`, `sort`, `bufio`, `math`, `math/bits`, `internal/byteorder`, `hash`, `hash/fnv`, `hash/adler32`, `hash/crc32`, `hash/crc64`, `container/heap`, `container/list`, `container/ring`, `path`, **`net/url`**, `encoding/base64`, `encoding/base32`, `encoding/hex`, `encoding/binary`, `encoding/csv`, `encoding/pem` (with `[ZGO-E001]` leak fix on line 308), `crypto/md5`, `crypto/sha1`, `crypto/sha256`, `crypto/sha512`, **`crypto/aes`**, **`crypto/cipher`**, `crypto/subtle`, `crypto/internal/constanttime`, `crypto/internal/fips140/{alias,sha256,sha512,subtle,aes,aes/gcm}`, `crypto/internal/fips140deps/byteorder`, **`compress/flate`**, **`compress/zlib`**, **`compress/gzip`**.
  - Plus **pure Linux-syscall `syscall` (files + sockets), `os`, `time`, `net` (TCP `Listen`/`Dial`/`Accept`), `net/netip`, `internal/godebug`**, and `fmt`, `unicode`, `iter`, `crypto`, `crypto/hmac`, `crypto/internal/boring`, `crypto/internal/fips140`, `crypto/internal/fips140only`, `internal/bytealg`, `strings`, `bytes`, `strconv`, `io`, `sync`, `sync/atomic`.
- `gocodegen/`:
  - `mir_x64.fc` (16K per-func MirVals, `*[N]T` slicing + `len`/`cap`), `x64.fc` (2 MB code / 64K labels & fixups, `_start` `argc`/`argv`/`envp` capture), `rt_map.fc`, `rt_bibop.fc`, `elf.fc`.
- `main.fc` + `gomod.fc` (uses FinCore `std/path` & `std/bytes` directly!): CLI (`zerogo build`, `zerogo lint [./...]`, `zerogo audit`, `zerogo version`) + `go.mod` parser + `vendor/` / `$GOMODCACHE` / local-module resolver + recursive `./...` walker.

### Verified Metrics (All 16 Unit Tests PASS + All 13 Real Go Examples EXACT MATCH vs Go 1.27.5)
- `make build && make test`: 16/16 PASS (`golex` ×2, `goast`, `gotype` ×2, `gomir` ×9, `gostd`, `gocodegen`).
- Compiler binary size: **~1.75 MB** (includes 777 KB of 139 embedded Go 1.27.5 stdlib files across 66 packages, 100% standalone `env -i`).
- Output sizes vs `go build -ldflags="-s -w"` (Go 1.27.5):
  - `hello.go`: **1,420 B** (1,078.9× smaller), `examples/shapes/`: **9,338 B** (165.4× smaller, `--no-heap` PASS, 0 lint warnings)
  - `examples/file_cli_and_verify.go`: **100 KB** vs 1.86 MB (**18.5× smaller**, 100% EXACT MATCH)
  - `examples/net_crypto_and_gzip.go` (TCP + `net/url` + FIPS-140 AES-256-GCM/CTR + `compress/gzip` + `zlib` + `flate`): **949 KB** vs 2.75 MB (**2.9× smaller**, 100% EXACT MATCH)

---

## 3. Known Gaps & High-Priority Next Steps

### A. Next Milestones (`v0.12.0` → `v1.0.0`) — Taking on TinyGo & Full Zero-GC Concurrency!
Always consult `/home/rossen/dev/fincore-lang/finc/` (`compiler/codegen/`, `compiler/mir/vrange.fc`, `std/fiber/`, `std/datalog/`, `std/arena/`) to reuse FinCore's proven designs and stdlib directly, and fix FinCore itself first if any compiler/stdlib issue is found.
1. **`v0.12.0` — Multi-Device Backends (`--target=wasm32`, `--target=rp2040` ARM Thumb-16, `--target=avr`) — Taking on TinyGo!**
   - Mirror FinCore's proven `compiler/codegen/{wasm_mir.fc, thumb_mir.fc, avr_mir.fc}` directly on top of `gomir/` to compile **unmodified standard Go** into tiny zero-GC, zero-LLVM WebAssembly (`.wasm`), RP2040/Cortex-M0+ (`.uf2`/`.elf`), and AVR Arduino (`.hex`) binaries with `--no-heap` static SRAM proofs!
2. **`v0.13.0` — Zero-GC Concurrency Runtime & `encoding/json`:**
   - Linux `clone()`/`futex` (or FinCore `std/fiber`-inspired M:N runtime) for real `go f()` goroutines + `chan T` + `select` + static goroutine/channel leak check, plus zero-GC `encoding/json` & `net/http` client/server.
3. **`v1.0.0` — Value-Range Datalog BCE (`finc/compiler/mir/vrange.fc`), Tier-3 Local ORC, & Full Benchmarks:**
   - Upgrade BCE & abstract interpretation with Flix-style Datalog relational intervals from FinCore's `vrange.fc`, add Tier-3 local ORC cycle collector, and publish full Go 1.27.5 & TinyGo comparison benchmarks.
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
cd /home/rossen/dev/zerogo
make build              # packs gostd/std.bin + builds standalone bin/zerogo
make test               # runs all 16 FinCore unit tests across 6 packages
./bin/zerogo build --no-heap -v -o /tmp/shapes examples/shapes
./bin/zerogo lint examples/bibop_cache.go
./bin/zerogo audit examples/net_crypto_and_gzip.go
gh run list --repo rosenk/zerogo --limit 5
```

Related FinCore repo: `/home/rossen/dev/fincore-lang/finc` (`make lint && make bootstrap` to validate any FinCore compiler fix).
