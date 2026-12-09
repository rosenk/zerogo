// Pure-Go bytes package (Go stdlib API, zero-GC compatible).
package bytes

import "internal/bytealg"

func Compare(a, b []byte) int {
	return bytealg.Compare(a, b)
}

func Equal(a, b []byte) bool {
	return Compare(a, b) == 0
}

func IndexByte(b []byte, c byte) int {
	return bytealg.IndexByte(b, c)
}

func HasPrefix(s, prefix []byte) bool {
	if len(s) < len(prefix) {
		return false
	}
	return Equal(s[:len(prefix)], prefix)
}

func HasSuffix(s, suffix []byte) bool {
	if len(s) < len(suffix) {
		return false
	}
	return Equal(s[len(s)-len(suffix):], suffix)
}

func Count(s, sep []byte) int {
	if len(sep) == 0 {
		return len(s) + 1
	}
	if len(sep) == 1 {
		return bytealg.Count(s, sep[0])
	}
	n := 0
	for len(s) >= len(sep) {
		if HasPrefix(s, sep) {
			n++
			s = s[len(sep):]
		} else {
			s = s[1:]
		}
	}
	return n
}

type Buffer struct {
	buf []byte
}

func (b *Buffer) Len() int {
	return len(b.buf)
}

func (b *Buffer) Reset() {
	b.buf = b.buf[:0]
}

func (b *Buffer) WriteByte(c byte) error {
	b.buf = append(b.buf, c)
	return nil
}

func (b *Buffer) Write(p []byte) (int, error) {
	for i := 0; i < len(p); i++ {
		b.buf = append(b.buf, p[i])
	}
	return len(p), nil
}

func (b *Buffer) WriteString(s string) (int, error) {
	for i := 0; i < len(s); i++ {
		b.buf = append(b.buf, s[i])
	}
	return len(s), nil
}

func (b *Buffer) Bytes() []byte {
	return b.buf
}

func (b *Buffer) String() string {
	return string(b.buf)
}
