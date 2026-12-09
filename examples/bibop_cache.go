package main

import "fmt"

type Scorer interface {
	Points() int
}

type Session struct {
	ID    int
	Score int
}

func (s *Session) Points() int {
	return s.Score
}

type Bonus struct {
	Extra int
}

func (b *Bonus) Points() int {
	return b.Extra * 2
}

var gPinned *Session

func main() {
	// 1. Tier 0 Stack: non-escaping local
	local := &Session{ID: 0, Score: 5}

	// 2. Per-call-site Andersen devirtualization: Scorer is globally polymorphic
	//    (*Session and *Bonus), yet `onlySess.Points()` only ever points to *Session!
	var onlySess Scorer = &Session{ID: 1, Score: 100}
	devirtPts := onlySess.Points()

	var mixed Scorer = &Session{ID: 2, Score: 50}
	if local.Score > 1 {
		mixed = &Bonus{Extra: 30}
	}
	polyPts := mixed.Points()

	// 3. Tier 2 Linear (Unique, 0-RC) on 16 KiB BiBOP Slab:
	//    Allocate 500 sessions stored into a map (crosses multiple BiBOP pages!)
	cache := make(map[int]*Session)
	for i := 0; i < 500; i++ {
		cache[i] = &Session{ID: i, Score: i*3 + 1}
	}
	sum := 0
	for i := 0; i < 500; i++ {
		sum += cache[i].Score
	}

	// 4. Tier 2 BiBOP-RC (Shared/aliased non-LIFO): aliased to global `gPinned`
	shared := &Session{ID: 999, Score: 777}
	gPinned = shared

	fmt.Printf("local=%d devirt=%d poly=%d bibop500=%d pinned=%d\n",
		local.Points(), devirtPts, polyPts, sum, gPinned.Points())
}
