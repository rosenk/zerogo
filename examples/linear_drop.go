package main

import "fmt"

type Entry struct {
	Key   int
	Value int
}

// Demonstrates ZeroGo's automatic Tier2Linear (0-RC) BiBOP reclamation on `delete`:
// 100,000 insert + delete cycles of `*Entry` structs into a map reuse the SAME
// single 16 KiB BiBOP slab page in constant memory with ZERO RC and ZERO GC!
func main() {
	m := make(map[int]*Entry)
	sum := 0
	for i := 0; i < 100000; i++ {
		k := i & 31
		if _, ok := m[k]; ok {
			delete(m, k)
		}
		m[k] = &Entry{Key: i, Value: (i * 7) & 1023}
		sum += m[k].Value
	}
	fmt.Printf("linear_drop_100k: len=%d sum=%d\n", len(m), sum)
}
