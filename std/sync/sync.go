// Pure-Go sync package (Go stdlib API, zero-GC cooperative fiber compatible).
package sync

import "internal/zfiber"

type Once struct {
	done bool
	m    Mutex
}

func (o *Once) Do(f func()) {
	if o.done {
		return
	}
	o.m.Lock()
	defer o.m.Unlock()
	if !o.done {
		o.done = true
		f()
	}
}

func OnceFunc(f func()) func() {
	var once Once
	return func() {
		once.Do(f)
	}
}

func OnceValue[T any](f func() T) func() T {
	var once Once
	var res T
	return func() T {
		once.Do(func() {
			res = f()
		})
		return res
	}
}

type Mutex struct {
	locked bool
}

func (m *Mutex) Lock() {
	for m.locked {
		zfiber.Yield()
	}
	m.locked = true
}

func (m *Mutex) Unlock() {
	m.locked = false
}

type RWMutex struct {
	mu Mutex
}

func (rw *RWMutex) Lock()    { rw.mu.Lock() }
func (rw *RWMutex) Unlock()  { rw.mu.Unlock() }
func (rw *RWMutex) RLock()   { rw.mu.Lock() }
func (rw *RWMutex) RUnlock() { rw.mu.Unlock() }

type WaitGroup struct {
	counter int
}

func (wg *WaitGroup) Add(delta int) {
	wg.counter += delta
	if wg.counter < 0 {
		panic("sync: negative WaitGroup counter")
	}
}

func (wg *WaitGroup) Done() {
	wg.Add(-1)
}

func (wg *WaitGroup) Wait() {
	for wg.counter > 0 {
		zfiber.Yield()
	}
}
