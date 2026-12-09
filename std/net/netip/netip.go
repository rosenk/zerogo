// Pure-Go net/netip subset for ZeroGo (supports IPv4 & IPv6 literal parsing for net/url).
package netip

import "errors"

type Addr struct {
	valid bool
	is4   bool
}

func (ip Addr) IsValid() bool { return ip.valid }
func (ip Addr) Is4() bool     { return ip.valid && ip.is4 }
func (ip Addr) Is6() bool     { return ip.valid && !ip.is4 }

func parseV4(s string) bool {
	part := 0
	val := 0
	digits := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			if digits == 1 && val == 0 {
				return false // no leading zeros in netip
			}
			val = val*10 + int(c-'0')
			digits++
			if val > 255 || digits > 3 {
				return false
			}
		} else if c == '.' {
			if digits == 0 || part >= 3 {
				return false
			}
			part++
			val = 0
			digits = 0
		} else {
			return false
		}
	}
	return digits > 0 && part == 3
}

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func parseV6(s string) bool {
	// Strip optional %zone
	for i := 0; i < len(s); i++ {
		if s[i] == '%' {
			if i+1 >= len(s) {
				return false
			}
			s = s[:i]
			break
		}
	}
	if len(s) < 2 {
		return false
	}
	groups := 0
	doubleColon := false
	i := 0
	if s[0] == ':' {
		if len(s) < 2 || s[1] != ':' {
			return false
		}
		doubleColon = true
		i = 2
		if i == len(s) {
			return true
		}
	}
	for i < len(s) {
		if groups >= 8 {
			return false
		}
		// Check for embedded IPv4 tail
		hasDot := false
		for j := i; j < len(s) && s[j] != ':'; j++ {
			if s[j] == '.' {
				hasDot = true
				break
			}
		}
		if hasDot {
			if !parseV4(s[i:]) || groups > 6 {
				return false
			}
			groups += 2
			i = len(s)
			break
		}
		digits := 0
		for i < len(s) && isHex(s[i]) {
			digits++
			i++
		}
		if digits == 0 || digits > 4 {
			return false
		}
		groups++
		if i == len(s) {
			break
		}
		if s[i] != ':' {
			return false
		}
		i++
		if i == len(s) {
			return false
		}
		if s[i] == ':' {
			if doubleColon {
				return false
			}
			doubleColon = true
			i++
			if i == len(s) {
				break
			}
		}
	}
	if doubleColon {
		return groups < 8
	}
	return groups == 8
}

func ParseAddr(s string) (Addr, error) {
	if parseV4(s) {
		return Addr{valid: true, is4: true}, nil
	}
	if parseV6(s) {
		return Addr{valid: true, is4: false}, nil
	}
	return Addr{}, errors.New("netip.ParseAddr: invalid IP address")
}
