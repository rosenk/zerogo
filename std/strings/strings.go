// Pure-Go strings package (Go stdlib API, zero-GC compatible).
package strings

import (
	"internal/bytealg"
	"io"
	"unicode/utf8"
)

func Compare(a, b string) int {
	return bytealg.CompareString(a, b)
}

func HasPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return s[:len(prefix)] == prefix
}

func HasSuffix(s, suffix string) bool {
	if len(s) < len(suffix) {
		return false
	}
	return s[len(s)-len(suffix):] == suffix
}

func IndexByte(s string, c byte) int {
	return bytealg.IndexByteString(s, c)
}

func Index(s, substr string) int {
	n := len(substr)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return IndexByte(s, substr[0])
	}
	if n > len(s) {
		return -1
	}
	limit := len(s) - n
	for i := 0; i <= limit; i++ {
		if s[i] == substr[0] && s[i:i+n] == substr {
			return i
		}
	}
	return -1
}

func LastIndex(s, substr string) int {
	n := len(substr)
	if n == 0 {
		return len(s)
	}
	if n > len(s) {
		return -1
	}
	for i := len(s) - n; i >= 0; i-- {
		if s[i] == substr[0] && s[i:i+n] == substr {
			return i
		}
	}
	return -1
}

func Contains(s, substr string) bool {
	return Index(s, substr) >= 0
}

func Count(s, substr string) int {
	if len(substr) == 0 {
		return len(s) + 1
	}
	if len(substr) == 1 {
		return bytealg.CountString(s, substr[0])
	}
	n := 0
	for {
		i := Index(s, substr)
		if i == -1 {
			return n
		}
		n++
		s = s[i+len(substr):]
	}
}

func Repeat(s string, count int) string {
	if count <= 0 || len(s) == 0 {
		return ""
	}
	buf := make([]byte, len(s)*count)
	pos := 0
	for c := 0; c < count; c++ {
		for i := 0; i < len(s); i++ {
			buf[pos] = s[i]
			pos++
		}
	}
	return string(buf)
}

func ToUpper(s string) string {
	buf := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c = c - 'a' + 'A'
		}
		buf[i] = c
	}
	return string(buf)
}

func ToLower(s string) string {
	buf := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c = c - 'A' + 'a'
		}
		buf[i] = c
	}
	return string(buf)
}

func isASCIIWhitespace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

func TrimSpace(s string) string {
	lo := 0
	hi := len(s)
	for lo < hi && isASCIIWhitespace(s[lo]) {
		lo++
	}
	for hi > lo && isASCIIWhitespace(s[hi-1]) {
		hi--
	}
	return s[lo:hi]
}

func Split(s, sep string) []string {
	if len(sep) == 0 {
		out := make([]string, len(s))
		for i := 0; i < len(s); i++ {
			out[i] = s[i : i+1]
		}
		return out
	}
	n := Count(s, sep) + 1
	out := make([]string, n)
	idx := 0
	for idx+1 < n {
		m := Index(s, sep)
		if m < 0 {
			break
		}
		out[idx] = s[:m]
		s = s[m+len(sep):]
		idx++
	}
	out[idx] = s
	return out
}

func Join(elems []string, sep string) string {
	if len(elems) == 0 {
		return ""
	}
	if len(elems) == 1 {
		return elems[0]
	}
	n := len(sep) * (len(elems) - 1)
	for i := 0; i < len(elems); i++ {
		n += len(elems[i])
	}
	buf := make([]byte, n)
	pos := 0
	for i := 0; i < len(elems); i++ {
		if i > 0 {
			for k := 0; k < len(sep); k++ {
				buf[pos] = sep[k]
				pos++
			}
		}
		el := elems[i]
		for k := 0; k < len(el); k++ {
			buf[pos] = el[k]
			pos++
		}
	}
	return string(buf)
}

func ReplaceAll(s, old, new string) string {
	if len(old) == 0 {
		return s
	}
	parts := Split(s, old)
	return Join(parts, new)
}

type Builder struct {
	buf []byte
}

func (b *Builder) Len() int {
	return len(b.buf)
}

func (b *Builder) Reset() {
	b.buf = b.buf[:0]
}

func (b *Builder) Grow(n int) {
	if n <= 0 {
		return
	}
	if cap(b.buf)-len(b.buf) < n {
		nb := make([]byte, len(b.buf), 2*cap(b.buf)+n)
		copy(nb, b.buf)
		b.buf = nb
	}
}

func (b *Builder) WriteByte(c byte) error {
	b.buf = append(b.buf, c)
	return nil
}

func (b *Builder) WriteString(s string) (int, error) {
	for i := 0; i < len(s); i++ {
		b.buf = append(b.buf, s[i])
	}
	return len(s), nil
}

func (b *Builder) Write(p []byte) (int, error) {
	for i := 0; i < len(p); i++ {
		b.buf = append(b.buf, p[i])
	}
	return len(p), nil
}

func (b *Builder) String() string {
	return string(b.buf)
}

type Reader struct {
	s string
	i int64
}

func NewReader(s string) *Reader { return &Reader{s: s} }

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

func IndexRune(s string, r rune) int {
	if r < utf8.RuneSelf && r >= 0 {
		return IndexByte(s, byte(r))
	}
	for i := 0; i < len(s); {
		cr, sz := utf8.DecodeRuneInString(s[i:])
		if cr == r {
			return i
		}
		i += sz
	}
	return -1
}

func ContainsRune(s string, r rune) bool {
	return IndexRune(s, r) >= 0
}

func TrimRight(s, cutset string) string {
	if s == "" || cutset == "" {
		return s
	}
	end := len(s)
	for end > 0 {
		if IndexByte(cutset, s[end-1]) < 0 {
			break
		}
		end--
	}
	return s[:end]
}

func IndexAny(s, chars string) int {
	if chars == "" {
		return -1
	}
	for i := 0; i < len(s); {
		r, sz := utf8.DecodeRuneInString(s[i:])
		if IndexRune(chars, r) >= 0 {
			return i
		}
		i += sz
	}
	return -1
}

func ContainsAny(s, chars string) bool {
	return IndexAny(s, chars) >= 0
}

func Cut(s, sep string) (before, after string, found bool) {
	if i := Index(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, "", false
}

func LastIndexByte(s string, c byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == c {
			return i
		}
	}
	return -1
}
