package ban

import "strings"

// validIPNoReservedRange is filter_var($ip, FILTER_VALIDATE_IP, FILTER_FLAG_NO_RES_RANGE) !==
// FALSE, ported from PHP 8.4.28 (ext/filter/logical_filters.c: php_filter_validate_ip and its
// helpers). It is pinned by testdata/php_ip_filter_corpus.json.
//
// Two PHP details are kept on purpose:
//   - an IPv6 address with an embedded IPv4 part is always classified as IPv4-mapped
//     (::ffff:0:0/96), whatever its first groups are, so FILTER_FLAG_NO_RES_RANGE rejects
//     every such address (1:2:3:4:5:6:1.2.3.4 included);
//   - the documentation and other special-purpose ranges are not "reserved" in PHP's table.
//
// adapt: belongs with the other PHP filter ports in component/utility, which this port may
// not change; move it there when that package is open.
func validIPNoReservedRange(s string) bool {
	return validIP(s, false, true)
}

// validIP is php_filter_validate_ip() without FILTER_FLAG_IPV4/IPV6, with FILTER_FLAG_NO_RES_RANGE
// when noRes is set (noPriv is FILTER_FLAG_NO_PRIV_RANGE).
func validIP(s string, noPriv, noRes bool) bool {
	var ip [8]int
	var global, reserved, private, special bool
	switch {
	case strings.Contains(s, ":"):
		if !validateIPv6(s, &ip) {
			return false
		}
		special = ipv6StatusFlags(ip, &global, &reserved, &private)
	case strings.Contains(s, "."):
		if !validateIPv4(s, ip[:4]) {
			return false
		}
		special = ipv4StatusFlags(ip, &global, &reserved, &private)
	default:
		return false
	}
	if !special {
		return true
	}
	if noPriv && private {
		return false
	}
	if noRes && reserved {
		return false
	}
	return true
}

// validateIPv4 is _php_filter_validate_ipv4(): four decimal octets, no leading zeros.
func validateIPv4(s string, ip []int) bool {
	i, n := 0, 0
	for i < len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		leadingZero := s[i] == '0'
		m := 1
		num := int(s[i] - '0')
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			num = num*10 + int(s[i]-'0')
			i++
			m++
			if num > 255 || m > 3 {
				return false
			}
		}
		if leadingZero && (num != 0 || m > 1) {
			return false
		}
		ip[n] = num
		n++
		if n == 4 {
			return i == len(s)
		}
		if i >= len(s) || s[i] != '.' {
			return false
		}
		i++
	}
	return false
}

// validateIPv6 is _php_filter_validate_ipv6() with an ip array: the groups, "::" expanded,
// or ::ffff:a.b.c.d for an address with an embedded IPv4 part.
func validateIPv6(str string, ip *[8]int) bool {
	compressedPos := -1
	blocks := 0
	var ip4elm [4]int
	hasIPv4 := false
	length := len(str)
	if dot := strings.IndexByte(str, '.'); dot >= 0 {
		hasIPv4 = true
		start := dot
		for start > 0 && str[start-1] != ':' {
			start--
		}
		if !validateIPv4(str[start:], ip4elm[:]) {
			return false
		}
		length = start
		if length < 2 {
			return false
		}
		if str[start-2] != ':' {
			// Don't include the ':' before the IPv4 part unless it is a '::'.
			length--
		}
		blocks = 2
	}
	i := 0
	for i < length {
		if str[i] == ':' {
			i++
			if i >= length {
				// Cannot end in ':' without a previous ':'.
				return false
			}
			if str[i] == ':' {
				if compressedPos >= 0 {
					return false
				}
				if blocks < 8 {
					ip[blocks] = -1
				}
				compressedPos = blocks
				blocks++
				i++
				if i == length {
					if blocks > 8 {
						return false
					}
					break // goto fixup_ip
				}
			} else if i-1 == 0 {
				// No leading ':' without another ':' following.
				return false
			}
		}
		num, n := 0, 0
		for i < length {
			c := str[i]
			switch {
			case c >= '0' && c <= '9':
				num = 16*num + int(c-'0')
			case c >= 'a' && c <= 'f':
				num = 16*num + int(c-'a') + 10
			case c >= 'A' && c <= 'F':
				num = 16*num + int(c-'A') + 10
			default:
				goto done
			}
			n++
			i++
		}
	done:
		if blocks < 8 {
			ip[blocks] = num
		}
		if n < 1 || n > 4 {
			return false
		}
		blocks++
		if blocks > 8 {
			return false
		}
	}
	if hasIPv4 {
		for k := 0; k < 5; k++ {
			ip[k] = 0
		}
		ip[5] = 0xffff
		ip[6] = 256*ip4elm[0] + ip4elm[1]
		ip[7] = 256*ip4elm[2] + ip4elm[3]
	} else if compressedPos >= 0 && blocks <= 8 {
		offset := 8 - blocks
		for k := 7; k > compressedPos+offset; k-- {
			ip[k] = ip[k-offset]
		}
		for k := compressedPos + offset; k >= compressedPos; k-- {
			ip[k] = 0
		}
	}
	return (compressedPos >= 0 && blocks <= 8) || blocks == 8
}

// ipv4StatusFlags is ipv4_get_status_flags() (RFC 6890): false for an address in no special
// block. Two branches PHP can never reach (0.0.0.0, which ip[0] == 0 has taken, and
// 255.255.255.255, which ip[0] >= 240 has) are left out.
func ipv4StatusFlags(ip [8]int, global, reserved, private *bool) bool {
	switch {
	case ip[0] == 0:
		*reserved = true
	case ip[0] == 10:
		*private = true
	case ip[0] == 100 && ip[1] >= 64 && ip[1] <= 127:
	case ip[0] == 127:
		*reserved = true
	case ip[0] == 169 && ip[1] == 254:
		*reserved = true
	case ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31:
		*private = true
	case ip[0] == 192 && ip[1] == 0 && ip[2] == 0:
	case ip[0] == 192 && ip[1] == 0 && ip[2] == 2:
	case ip[0] == 192 && ip[1] == 88 && ip[2] == 99:
		*global = true
	case ip[0] == 192 && ip[1] == 168:
		*private = true
	case ip[0] == 198 && ip[1] >= 18 && ip[1] <= 19:
	case ip[0] == 198 && ip[1] == 51 && ip[2] == 100:
	case ip[0] == 203 && ip[1] == 0 && ip[2] == 113:
	case ip[0] >= 240 && ip[1] <= 255:
		*reserved = true
	default:
		return false
	}
	return true
}

// ipv6StatusFlags is ipv6_get_status_flags() (RFC 6890).
func ipv6StatusFlags(ip [8]int, global, reserved, private *bool) bool {
	zero6 := ip[0] == 0 && ip[1] == 0 && ip[2] == 0 && ip[3] == 0 && ip[4] == 0 && ip[5] == 0
	switch {
	case zero6 && ip[6] == 0 && ip[7] == 0:
		*reserved = true
	case zero6 && ip[6] == 0 && ip[7] == 1:
		*reserved = true
	case ip[0] == 0x0064 && ip[1] == 0xff9b:
		*global = true
	case ip[0] == 0 && ip[1] == 0 && ip[2] == 0 && ip[3] == 0 && ip[4] == 0 && ip[5] == 0xffff:
		*reserved = true
	case ip[0] == 0x0100 && ip[1] == 0 && ip[2] == 0 && ip[3] == 0:
	case ip[0] == 0x2001 && ip[1] == 0x0000:
	case ip[0] == 0x2001 && ip[1] <= 0x01ff:
	case ip[0] == 0x2001 && ip[1] == 0x0db8:
	case ip[0] == 0x2001 && ip[1] >= 0x0010 && ip[1] <= 0x001f:
	case ip[0] == 0x2002:
	case ip[0] >= 0xfc00 && ip[0] <= 0xfdff:
		*private = true
	case ip[0] >= 0xfe80 && ip[0] <= 0xfebf:
		*reserved = true
	default:
		return false
	}
	return true
}
