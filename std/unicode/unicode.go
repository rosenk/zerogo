// Pure-Go unicode classification helpers (Go 1.27.5 API).
package unicode

const (
	MaxRune         = '\U0010FFFF'
	ReplacementChar = '\uFFFD'
	MaxASCII        = '\u007F'
	MaxLatin1       = '\u00FF'
)

func IsSpace(r rune) bool {
	if uint32(r) <= MaxLatin1 {
		switch r {
		case '\t', '\n', '\v', '\f', '\r', ' ', 0x85, 0xA0:
			return true
		}
		return false
	}
	if r >= 0x2000 && r <= 0x200A {
		return true
	}
	switch r {
	case 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000:
		return true
	}
	return false
}

func IsDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func IsNumber(r rune) bool {
	return r >= '0' && r <= '9'
}

func IsUpper(r rune) bool {
	return (r >= 'A' && r <= 'Z') || (r >= 0xC0 && r <= 0xD6) || (r >= 0xD8 && r <= 0xDE)
}

func IsLower(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 0xDF && r <= 0xF6) || (r >= 0xF8 && r <= 0xFF)
}

func IsLetter(r rune) bool {
	return IsUpper(r) || IsLower(r)
}

func ToUpper(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - ('a' - 'A')
	}
	return r
}

func ToLower(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}
