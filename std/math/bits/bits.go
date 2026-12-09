// Pure-Go math/bits package (64-bit platform).
package bits

func Len64(x uint64) int {
	n := 0
	for x != 0 {
		x >>= 1
		n++
	}
	return n
}

func Len(x uint) int {
	return Len64(uint64(x))
}

func LeadingZeros64(x uint64) int {
	return 64 - Len64(x)
}

func TrailingZeros64(x uint64) int {
	if x == 0 {
		return 64
	}
	n := 0
	for (x & 1) == 0 {
		x >>= 1
		n++
	}
	return n
}

func OnesCount64(x uint64) int {
	n := 0
	for x != 0 {
		x &= x - 1
		n++
	}
	return n
}

func RotateLeft64(x uint64, k int) uint64 {
	s := uint64(k) & 63
	return (x << s) | (x >> (64 - s))
}
