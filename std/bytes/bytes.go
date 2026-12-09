// Pure-Go bytes package (Go stdlib API, zero-GC compatible).
package bytes

import (
	"internal/bytealg"
	"io"
	"unicode/utf8"
)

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

func Clone(b []byte) []byte {
	if b == nil {
		return nil
	}
	return append([]byte{}, b...)
}

func Join(s [][]byte, sep []byte) []byte {
	if len(s) == 0 {
		return []byte{}
	}
	if len(s) == 1 {
		return append([]byte(nil), s[0]...)
	}
	n := len(sep) * (len(s) - 1)
	for _, v := range s {
		n += len(v)
	}
	b := make([]byte, n)
	bp := copy(b, s[0])
	for _, v := range s[1:] {
		bp += copy(b[bp:], sep)
		bp += copy(b[bp:], v)
	}
	return b
}

type Buffer struct {
	buf []byte
	off int
}

func NewBuffer(buf []byte) *Buffer { return &Buffer{buf: buf} }

func NewBufferString(s string) *Buffer { return &Buffer{buf: []byte(s)} }

func (b *Buffer) Len() int {
	return len(b.buf) - b.off
}

func (b *Buffer) Reset() {
	b.buf = b.buf[:0]
	b.off = 0
}

func (b *Buffer) WriteByte(c byte) error {
	b.buf = append(b.buf, c)
	return nil
}

func (b *Buffer) Write(p []byte) (int, error) {
	b.buf = append(b.buf, p...)
	return len(p), nil
}

func (b *Buffer) WriteString(s string) (int, error) {
	b.buf = append(b.buf, s...)
	return len(s), nil
}

func (b *Buffer) Read(p []byte) (int, error) {
	if b.off >= len(b.buf) {
		b.Reset()
		if len(p) == 0 {
			return 0, nil
		}
		return 0, io.EOF
	}
	n := copy(p, b.buf[b.off:])
	b.off += n
	return n, nil
}

func (b *Buffer) ReadByte() (byte, error) {
	if b.off >= len(b.buf) {
		b.Reset()
		return 0, io.EOF
	}
	c := b.buf[b.off]
	b.off++
	return c, nil
}

func (b *Buffer) Bytes() []byte {
	return b.buf[b.off:]
}

func (b *Buffer) String() string {
	return string(b.buf[b.off:])
}

type Reader struct {
	s []byte
	i int64
}

func NewReader(b []byte) *Reader { return &Reader{s: b} }

func (r *Reader) Len() int {
	if r.i >= int64(len(r.s)) {
		return 0
	}
	return int(int64(len(r.s)) - r.i)
}

func (r *Reader) Read(b []byte) (n int, err error) {
	if r.i >= int64(len(r.s)) {
		return 0, io.EOF
	}
	n = copy(b, r.s[r.i:])
	r.i += int64(n)
	return
}

func (r *Reader) ReadByte() (byte, error) {
	if r.i >= int64(len(r.s)) {
		return 0, io.EOF
	}
	b := r.s[r.i]
	r.i++
	return b, nil
}

func Index(s, sep []byte) int {
	n := len(sep)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return IndexByte(s, sep[0])
	}
	if n > len(s) {
		return -1
	}
	for i := 0; i <= len(s)-n; i++ {
		if s[i] == sep[0] && Equal(s[i:i+n], sep) {
			return i
		}
	}
	return -1
}

func LastIndex(s, sep []byte) int {
	n := len(sep)
	if n == 0 {
		return len(s)
	}
	if n == 1 {
		return bytealg.LastIndexByte(s, sep[0])
	}
	if n > len(s) {
		return -1
	}
	for i := len(s) - n; i >= 0; i-- {
		if s[i] == sep[0] && Equal(s[i:i+n], sep) {
			return i
		}
	}
	return -1
}

func Cut(s, sep []byte) (before, after []byte, found bool) {
	if i := Index(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, nil, false
}

func IndexRune(s []byte, r rune) int {
	if r < utf8.RuneSelf && r >= 0 {
		return IndexByte(s, byte(r))
	}
	for i := 0; i < len(s); {
		cr, sz := utf8.DecodeRune(s[i:])
		if cr == r {
			return i
		}
		i += sz
	}
	return -1
}

func IndexFunc(s []byte, f func(r rune) bool) int {
	for i := 0; i < len(s); {
		r, sz := utf8.DecodeRune(s[i:])
		if f(r) {
			return i
		}
		i += sz
	}
	return -1
}

func ContainsAny(b []byte, chars string) bool {
	if chars == "" {
		return false
	}
	for i := 0; i < len(b); {
		r, sz := utf8.DecodeRune(b[i:])
		for j := 0; j < len(chars); {
			cr, csz := utf8.DecodeRuneInString(chars[j:])
			if r == cr {
				return true
			}
			j += csz
		}
		i += sz
	}
	return false
}

func TrimRight(s []byte, cutset string) []byte {
	end := len(s)
	for end > 0 {
		r, sz := utf8.DecodeLastRune(s[:end])
		found := false
		for j := 0; j < len(cutset); {
			cr, csz := utf8.DecodeRuneInString(cutset[j:])
			if r == cr {
				found = true
				break
			}
			j += csz
		}
		if !found {
			break
		}
		end -= sz
	}
	return s[:end]
}

func isASCIISpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

func TrimSpace(s []byte) []byte {
	start := 0
	for start < len(s) && isASCIISpace(s[start]) {
		start++
	}
	end := len(s)
	for end > start && isASCIISpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func LastIndexByte(s []byte, c byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == c {
			return i
		}
	}
	return -1
}

func Repeat(b []byte, count int) []byte {
	if count == 0 || len(b) == 0 {
		return []byte{}
	}
	if count < 0 {
		panic("bytes: negative Repeat count")
	}
	nb := make([]byte, len(b)*count)
	bp := copy(nb, b)
	for bp < len(nb) {
		copy(nb[bp:], nb[:bp])
		bp *= 2
	}
	return nb
}
