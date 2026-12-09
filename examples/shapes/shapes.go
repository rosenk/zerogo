package main

import "fmt"

// Monomorphic interface: ZeroGo's whole-program devirtualization proves only
// *StdoutLogger implements Logger and compiles every log.Log(...) call into a
// direct static call with ZERO vtable overhead.
type Logger interface {
	Log(tag string, val int)
}

type StdoutLogger struct {
	Prefix string
}

func (l *StdoutLogger) Log(tag string, val int) {
	fmt.Printf("%s %s=%d\n", l.Prefix, tag, val)
}

// Polymorphic interface: implemented by both *Rect and *Circle.
type Shape interface {
	Area() int
	Name() string
}

type Rect struct {
	W int
	H int
}

func (r *Rect) Area() int {
	return r.W * r.H
}

func (r *Rect) Name() string {
	return "rect"
}

type Circle struct {
	R int
}

func (c *Circle) Area() int {
	return 3 * c.R * c.R
}

func (c *Circle) Name() string {
	return "circle"
}

// Resource with Close() — ZeroGo's ZGO-E001 statically requires every
// acquired *Resource to be closed (directly or via defer) before scope exit.
type Resource struct {
	ID int
}

func (r *Resource) Close() {
	fmt.Printf("closed resource #%d\n", r.ID)
}

func totalArea(shapes []Shape) int {
	sum := 0
	for _, s := range shapes {
		sum += s.Area()
	}
	return sum
}

func buildScoreMap() map[string]int {
	m := map[string]int{
		"go":   10,
		"c":    3,
		"zig":  7,
		"rust": 5,
	}
	m["go"]++
	m["rust"] += 5
	delete(m, "c")
	return m
}

// Scoped Tier-1 Region stress function: allocates a fresh slice + hash map on
// EVERY call and returns only a scalar int. ZeroGo statically proves nothing
// escapes and rewinds the Tier-1 bump region in O(1) (3 CPU instructions) on
// return, allowing 50,000+ calls in constant memory with ZERO GC!
func scratchWork(n int) int {
	buf := make([]int, 32)
	for i := 0; i < len(buf); i++ {
		buf[i] = (n + i) & 63
	}
	seen := make(map[int]int)
	seen[n] = buf[0]
	seen[n+1] = buf[31]
	return seen[n] + seen[n+1]
}

func testMapGrow() int {
	m := make(map[int]int)
	for i := 0; i < 100; i++ {
		m[i*7] = i * i
	}
	sum := 0
	for i := 0; i < 100; i++ {
		sum += m[i*7]
	}
	return sum + len(m)
}
