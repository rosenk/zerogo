package main

import "fmt"

func main() {
	res := &Resource{ID: 7}
	defer res.Close()

	// 1. Monomorphic devirtualized interface call
	var log Logger = &StdoutLogger{Prefix: "[shapes]"}

	// 2. Polymorphic interface dispatch over a slice of shapes
	shapes := []Shape{
		&Rect{W: 6, H: 7},
		&Circle{R: 5},
		&Rect{W: 3, H: 4},
	}
	for i := 0; i < len(shapes); i++ {
		log.Log(shapes[i].Name(), shapes[i].Area())
	}
	log.Log("total_area", totalArea(shapes))

	// 3. `any` boxing + type assertion
	var box any = 42
	v, ok := box.(int)
	_, ok2 := box.(bool)
	fmt.Printf("any assert: v=%d ok=%t ok2=%t\n", v, ok, ok2)

	// 4. Zero-GC open-addressing map[string]int
	scores := buildScoreMap()
	goVal, goOk := scores["go"]
	cVal, cOk := scores["c"]
	mapSum := 0
	for _, sc := range scores {
		mapSum += sc
	}
	fmt.Printf("map: len=%d go=%d(%t) c=%d(%t) sum=%d grow100=%d\n", len(scores), goVal, goOk, cVal, cOk, mapSum, testMapGrow())

	// 5. 50,000 calls to scratchWork — ~35 MiB total allocations reclaimed in O(1)
	// via scoped Tier-1 region rewind inside an 8 MiB region with ZERO GC!
	acc := 0
	for i := 0; i < 50000; i++ {
		acc += scratchWork(i)
	}
	fmt.Printf("scoped_region_50k=%d\n", acc)
}
