# ZeroGo (`zerogo`)

An independent, from-scratch, **zero-GC**, **zero-external-toolchain** native compiler for **100% standard Go** (zero extra syntax, full Go language specification), powered by the static-analysis, logic-programming, and direct-machine-code breakthroughs developed in [FinCore](../fincore-lang/fincore).

## Core Goals

1. **100% Standard Go Syntax** — compiles unmodified `.go` programs and `go.mod` modules with zero custom keywords or annotations.
2. **Zero Tracing Garbage Collector** — replaces Go's stop-the-world / concurrent mark-sweep GC with a **4-Tier Static Memory Engine**:
   - **Tier 0:** Context-sensitive Andersen Datalog escape analysis → stack / caller-frame allocation.
   - **Tier 1:** Interprocedural Tofte–Talpin lexical region/arena inference → O(1) bulk region deallocation.
   - **Tier 2:** Perceus / Lobster compile-time ownership & reuse analysis → unique `free` / non-atomic thread-local RC / minimal atomic RC.
   - **Tier 3:** Static type-graph acyclicity proofs (`!Reachable(T, T)`) + deterministic local Bacon–Rajan trial deletion (ORC) **only** for escaping potentially-cyclic types.
3. **FinCore-Grade Static Guarantees (via Whole-Program Inference)** — zero use-after-free, bounds-check elimination (Flix lattice), inferred capability/supply-chain auditing (`zerogo audit`), static data-race & resource-leak analysis, and compile-time `fmt`/`json` specialization without `reflect` bloat.
4. **Direct Native Machine Code** — zero GCC, zero LLVM, zero `as`/`ld`: unified typed MIR → x86-64 / Win64 / Wasm32 / AVR / Thumb direct ELF64/PE32+ emission with DWARF v4 and GDB TUI support.

See [DESIGN.md](./DESIGN.md) for the complete feasibility study, FinCore→Go transfer matrix, memory-engine theory, hard corners of full Go, and phased implementation roadmap.
