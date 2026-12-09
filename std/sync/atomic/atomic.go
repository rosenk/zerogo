package atomic

type Bool struct {
	v uint32
}

func (x *Bool) Load() bool { return x.v != 0 }
func (x *Bool) Store(val bool) {
	if val {
		x.v = 1
	} else {
		x.v = 0
	}
}
func (x *Bool) Swap(new bool) (old bool) {
	old = x.v != 0
	x.Store(new)
	return old
}
func (x *Bool) CompareAndSwap(old, new bool) (swapped bool) {
	if (x.v != 0) == old {
		x.Store(new)
		return true
	}
	return false
}

type Int32 struct{ v int32 }

func (x *Int32) Load() int32                    { return x.v }
func (x *Int32) Store(val int32)                { x.v = val }
func (x *Int32) Add(delta int32) (new int32)    { x.v += delta; return x.v }
func (x *Int32) Swap(new int32) (old int32)     { old = x.v; x.v = new; return old }
func (x *Int32) CompareAndSwap(old, new int32) bool {
	if x.v == old {
		x.v = new
		return true
	}
	return false
}

type Int64 struct{ v int64 }

func (x *Int64) Load() int64                    { return x.v }
func (x *Int64) Store(val int64)                { x.v = val }
func (x *Int64) Add(delta int64) (new int64)    { x.v += delta; return x.v }
func (x *Int64) Swap(new int64) (old int64)     { old = x.v; x.v = new; return old }
func (x *Int64) CompareAndSwap(old, new int64) bool {
	if x.v == old {
		x.v = new
		return true
	}
	return false
}

type Uint32 struct{ v uint32 }

func (x *Uint32) Load() uint32                    { return x.v }
func (x *Uint32) Store(val uint32)                { x.v = val }
func (x *Uint32) Add(delta uint32) (new uint32)   { x.v += delta; return x.v }
func (x *Uint32) Swap(new uint32) (old uint32)    { old = x.v; x.v = new; return old }
func (x *Uint32) CompareAndSwap(old, new uint32) bool {
	if x.v == old {
		x.v = new
		return true
	}
	return false
}

type Uint64 struct{ v uint64 }

func (x *Uint64) Load() uint64                    { return x.v }
func (x *Uint64) Store(val uint64)                { x.v = val }
func (x *Uint64) Add(delta uint64) (new uint64)   { x.v += delta; return x.v }
func (x *Uint64) Swap(new uint64) (old uint64)    { old = x.v; x.v = new; return old }
func (x *Uint64) CompareAndSwap(old, new uint64) bool {
	if x.v == old {
		x.v = new
		return true
	}
	return false
}


type Pointer[T any] struct {
	v *T
}

func (x *Pointer[T]) Load() *T             { return x.v }
func (x *Pointer[T]) Store(val *T)         { x.v = val }
func (x *Pointer[T]) Swap(new *T) (old *T) { old = x.v; x.v = new; return old }
func (x *Pointer[T]) CompareAndSwap(old, new *T) bool {
	if x.v == old {
		x.v = new
		return true
	}
	return false
}
