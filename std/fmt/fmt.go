// Pure-Go fmt formatting package (Go 1.27.5 API; Print/Println/Printf are also
// zero-heap compiler intrinsics when called directly).
package fmt

import (
	"errors"
	"io"
	"strconv"
	"strings"
)

type Stringer interface {
	String() string
}

// Print, Println, and Printf are intercepted by ZeroGo's zero-heap OpFmtCall intrinsic.
func Print(a ...any) (int, error)                 { return 0, nil }
func Println(a ...any) (int, error)               { return 0, nil }
func Printf(format string, a ...any) (int, error) { return 0, nil }

func formatValue(v any, verb byte) string {
	if v == nil {
		return "<nil>"
	}
	if s, ok := v.(string); ok {
		if verb == 'q' {
			return quoteString(s)
		}
		if verb == 'x' {
			return hexBytes([]byte(s), false)
		}
		if verb == 'X' {
			return hexBytes([]byte(s), true)
		}
		return s
	}
	if b, ok := v.([]byte); ok {
		if verb == 's' {
			return string(b)
		}
		if verb == 'q' {
			return quoteString(string(b))
		}
		if verb == 'x' {
			return hexBytes(b, false)
		}
		if verb == 'X' {
			return hexBytes(b, true)
		}
		return string(b)
	}
	if e, ok := v.(error); ok {
		if verb == 'q' {
			return quoteString(e.Error())
		}
		return e.Error()
	}
	if st, ok := v.(Stringer); ok {
		if verb == 'q' {
			return quoteString(st.String())
		}
		return st.String()
	}
	if n, ok := v.(int); ok {
		return formatInt(int64(n), verb)
	}
	if n, ok := v.(int64); ok {
		return formatInt(n, verb)
	}
	if n, ok := v.(int32); ok {
		if verb == 'c' {
			return string([]rune{n})
		}
		return formatInt(int64(n), verb)
	}
	if n, ok := v.(int16); ok {
		return formatInt(int64(n), verb)
	}
	if n, ok := v.(int8); ok {
		return formatInt(int64(n), verb)
	}
	if u, ok := v.(uint); ok {
		return formatUint(uint64(u), verb)
	}
	if u, ok := v.(uint64); ok {
		return formatUint(u, verb)
	}
	if u, ok := v.(uint32); ok {
		return formatUint(uint64(u), verb)
	}
	if u, ok := v.(uint16); ok {
		return formatUint(uint64(u), verb)
	}
	if u, ok := v.(byte); ok {
		if verb == 'c' {
			return string([]byte{u})
		}
		return formatUint(uint64(u), verb)
	}
	if b, ok := v.(bool); ok {
		if b {
			return "true"
		}
		return "false"
	}
	return "<value>"
}

func formatInt(n int64, verb byte) string {
	if verb == 'c' {
		return string([]rune{rune(n)})
	}
	if verb == 'x' || verb == 'X' {
		neg := n < 0
		var u uint64
		if neg {
			u = uint64(-n)
		} else {
			u = uint64(n)
		}
		s := formatUintHex(u, verb == 'X')
		if neg {
			return "-" + s
		}
		return s
	}
	return strconv.FormatInt(n, 10)
}

func formatUint(u uint64, verb byte) string {
	if verb == 'x' || verb == 'X' {
		return formatUintHex(u, verb == 'X')
	}
	if u == 0 {
		return "0"
	}
	var buf [24]byte
	i := len(buf)
	for u > 0 {
		i--
		buf[i] = byte('0' + u%10)
		u /= 10
	}
	return string(buf[i:])
}

func formatUintHex(u uint64, upper bool) string {
	digits := "0123456789abcdef"
	if upper {
		digits = "0123456789ABCDEF"
	}
	if u == 0 {
		return "0"
	}
	var buf [16]byte
	i := len(buf)
	for u > 0 {
		i--
		buf[i] = digits[u&0xF]
		u >>= 4
	}
	return string(buf[i:])
}

func hexBytes(b []byte, upper bool) string {
	digits := "0123456789abcdef"
	if upper {
		digits = "0123456789ABCDEF"
	}
	out := make([]byte, len(b)*2)
	for i := 0; i < len(b); i++ {
		out[i*2] = digits[b[i]>>4]
		out[i*2+1] = digits[b[i]&0xF]
	}
	return string(out)
}

func quoteString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func Sprintf(format string, a ...any) string {
	var b strings.Builder
	argIdx := 0
	for i := 0; i < len(format); {
		if format[i] != '%' {
			b.WriteByte(format[i])
			i++
			continue
		}
		i++
		if i >= len(format) {
			break
		}
		if format[i] == '%' {
			b.WriteByte('%')
			i++
			continue
		}
		padZero := false
		leftAlign := false
		for i < len(format) {
			if format[i] == '0' {
				padZero = true
				i++
			} else if format[i] == '-' {
				leftAlign = true
				i++
			} else if format[i] == '+' || format[i] == ' ' || format[i] == '#' {
				i++
			} else {
				break
			}
		}
		width := 0
		for i < len(format) && format[i] >= '0' && format[i] <= '9' {
			width = width*10 + int(format[i]-'0')
			i++
		}
		if i < len(format) && format[i] == '.' {
			i++
			for i < len(format) && format[i] >= '0' && format[i] <= '9' {
				i++
			}
		}
		if i >= len(format) {
			break
		}
		verb := format[i]
		i++
		var val any
		if argIdx < len(a) {
			val = a[argIdx]
			argIdx++
		}
		s := formatValue(val, verb)
		if width > len(s) {
			pad := byte(' ')
			if padZero && !leftAlign {
				pad = '0'
			}
			if leftAlign {
				b.WriteString(s)
				for p := len(s); p < width; p++ {
					b.WriteByte(' ')
				}
			} else {
				for p := len(s); p < width; p++ {
					b.WriteByte(pad)
				}
				b.WriteString(s)
			}
		} else {
			b.WriteString(s)
		}
	}
	return b.String()
}

func Sprint(a ...any) string {
	var b strings.Builder
	prevStr := false
	for i := 0; i < len(a); i++ {
		_, isStr := a[i].(string)
		if i > 0 && !prevStr && !isStr {
			b.WriteByte(' ')
		}
		b.WriteString(formatValue(a[i], 'v'))
		prevStr = isStr
	}
	return b.String()
}

func Sprintln(a ...any) string {
	var b strings.Builder
	for i := 0; i < len(a); i++ {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(formatValue(a[i], 'v'))
	}
	b.WriteByte('\n')
	return b.String()
}

func Errorf(format string, a ...any) error {
	return errors.New(Sprintf(format, a...))
}

func Fprintf(w io.Writer, format string, a ...any) (int, error) {
	return io.WriteString(w, Sprintf(format, a...))
}

func Fprint(w io.Writer, a ...any) (int, error) {
	return io.WriteString(w, Sprint(a...))
}

func Fprintln(w io.Writer, a ...any) (int, error) {
	return io.WriteString(w, Sprintln(a...))
}
