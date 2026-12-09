// Pure-Go sync package (Go stdlib API, zero-GC compatible).
package sync

type Once struct {
	done bool
}

func (o *Once) Do(f func()) {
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
	m.locked = true
}

func (m *Mutex) Unlock() {
	m.locked = false
}
