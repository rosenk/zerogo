// Pure-Go strconv package (Go stdlib API, zero-GC compatible).
package strconv

import "errors"

const IntSize = 64

var ErrSyntax = errors.New("invalid syntax")
var ErrRange = errors.New("value out of range")

type NumError struct {
	Func string
	Num  string
	Err  error
}

func (e *NumError) Error() string {
	return "strconv." + e.Func + ": parsing \"" + e.Num + "\": " + e.Err.Error()
}

func (e *NumError) Unwrap() error {
	return e.Err
}

func syntaxError(fn, str string) *NumError {
	return &NumError{Func: fn, Num: str, Err: ErrSyntax}
}

func FormatInt(i int64, base int) string {
	if base < 2 || base > 36 {
		return ""
	}
	digits := "0123456789abcdefghijklmnopqrstuvwxyz"
	if i == 0 {
		return "0"
	}
	neg := i < 0
	var u uint64
	if neg {
		u = uint64(-i)
	} else {
		u = uint64(i)
	}
	var tmp [65]byte
	pos := 65
	b := uint64(base)
	for u > 0 {
		pos--
		tmp[pos] = digits[u%b]
		u /= b
	}
	if neg {
		pos--
		tmp[pos] = '-'
	}
	out := make([]byte, 65-pos)
	for k := 0; k < len(out); k++ {
		out[k] = tmp[pos+k]
	}
	return string(out)
}

func Itoa(i int) string {
	return FormatInt(int64(i), 10)
}

func ParseInt(s string, base int, bitSize int) (int64, error) {
	if len(s) == 0 {
		return 0, syntaxError("ParseInt", s)
	}
	neg := false
	idx := 0
	if s[0] == '-' {
		neg = true
		idx = 1
	} else if s[0] == '+' {
		idx = 1
	}
	if idx >= len(s) {
		return 0, syntaxError("ParseInt", s)
	}
	if base == 0 {
		base = 10
		if s[idx] == '0' && idx+1 < len(s) && (s[idx+1] == 'x' || s[idx+1] == 'X') {
			base = 16
			idx += 2
		}
	}
	if idx >= len(s) {
		return 0, syntaxError("ParseInt", s)
	}
	var acc int64 = 0
	b := int64(base)
	for i := idx; i < len(s); i++ {
		c := s[i]
		var d int64 = -1
		if c >= '0' && c <= '9' {
			d = int64(c - '0')
		} else if c >= 'a' && c <= 'z' {
			d = int64(c-'a') + 10
		} else if c >= 'A' && c <= 'Z' {
			d = int64(c-'A') + 10
		}
		if d < 0 || d >= b {
			return 0, syntaxError("ParseInt", s)
		}
		acc = acc*b + d
	}
	if neg {
		acc = -acc
	}
	return acc, nil
}

func Atoi(s string) (int, error) {
	v, err := ParseInt(s, 10, 64)
	if err != nil {
		return 0, syntaxError("Atoi", s)
	}
	return int(v), nil
}

func FormatBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func ParseBool(str string) (bool, error) {
	if str == "1" || str == "t" || str == "T" || str == "true" || str == "TRUE" || str == "True" {
		return true, nil
	}
	if str == "0" || str == "f" || str == "F" || str == "false" || str == "FALSE" || str == "False" {
		return false, nil
	}
	return false, ErrSyntax
}

func Quote(s string) string {
	const hex = "0123456789abcdef"
	buf := make([]byte, 0, len(s)+2)
	buf = append(buf, '"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			buf = append(buf, '\\', '"')
		} else if c == '\\' {
			buf = append(buf, '\\', '\\')
		} else if c == '\n' {
			buf = append(buf, '\\', 'n')
		} else if c == '\r' {
			buf = append(buf, '\\', 'r')
		} else if c == '\t' {
			buf = append(buf, '\\', 't')
		} else if c < 0x20 || c >= 0x7f {
			buf = append(buf, '\\', 'x', hex[c>>4], hex[c&0xf])
		} else {
			buf = append(buf, c)
		}
	}
	buf = append(buf, '"')
	return string(buf)
}
