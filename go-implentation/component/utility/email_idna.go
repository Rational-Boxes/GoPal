package utility

import (
	"errors"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// This file ports the part of symfony/polyfill-intl-idn 1.43
// (Symfony\Polyfill\Intl\Idn\Idn) that DomainPart::isLabelTooLong() depends
// on: it calls
//
//	idn_to_ascii($label, IDNA_DEFAULT, INTL_IDNA_VARIANT_UTS46, $idnaInfo)
//
// and only looks at the IDNA_ERROR_LABEL_TOO_LONG bit of $idnaInfo['errors'].
// The reference container has no ext-intl, so PHP runs the polyfill. Steps
// that can only set other error bits (label validity, bidi, joiners, domain
// length) are left out.

// Constants of Symfony\Polyfill\Intl\Idn\Idn.
const (
	emailIDNMaxLabelSize         = 63
	emailIDNMaxCodePoints        = 255
	emailIDNMaxDecodePayloadSize = 1024
	emailIDNBase                 = 36
	emailIDNTMin                 = 1
	emailIDNTMax                 = 26
	emailIDNSkew                 = 38
	emailIDNDamp                 = 700
	emailIDNInitialBias          = 72
	emailIDNInitialN             = 128
	emailIDNMaxInt               = 2147483647
)

// emailIDNLabelTooLong reports whether idn_to_ascii() sets
// IDNA_ERROR_LABEL_TOO_LONG for domain (valid UTF-8, not empty).
func emailIDNLabelTooLong(domain string) bool {
	// Idn::idn_to_ascii(): beyond MAX_CODE_POINTS it returns false without
	// filling $idna_info, so egulias reads null['errors'] (null) and
	// concludes the label is not too long.
	if len(domain) > emailIDNMaxCodePoints && utf8.RuneCountInString(domain) > emailIDNMaxCodePoints {
		return false
	}

	labels := emailIDNProcess(domain)

	for i, label := range labels {
		// Only convert labels to punycode that contain non-ASCII code points.
		if emailHasNonASCII(label) {
			if encoded, err := emailPunycodeEncode(label); err == nil {
				labels[i] = "xn--" + encoded
			}
		}
	}

	// Idn::validateDomainAndLabelLength(), label part only.
	length := len(labels)
	if length > 1 && labels[length-1] == "" {
		length--
	}
	for i := 0; i < length; i++ {
		if len(labels[i]) > emailIDNMaxLabelSize {
			return true
		}
	}
	return false
}

// emailIDNProcess is Idn::process() for ToASCII with transitional
// processing and without STD3 rules, keeping only the steps that change the
// labels.
func emailIDNProcess(domain string) []string {
	// Step 1. Map each code point (Idn::mapCodePoints()).
	var b strings.Builder
	for _, r := range domain {
		if mapped, ok := emailIDNAMapping[r]; ok {
			b.WriteString(mapped)
		} else {
			b.WriteRune(r)
		}
	}

	// Step 2. Normalize to NFC.
	//
	// adapt: x/text's norm package stands in for symfony/polyfill-intl-normalizer;
	// their Unicode versions may differ for code points added recently.
	mapped := norm.NFC.String(b.String())

	// Step 3. Break into labels.
	labels := strings.Split(mapped, ".")

	// Step 4. Convert "xn--" labels to Unicode.
	for i, label := range labels {
		if !strings.HasPrefix(label, "xn--") {
			continue
		}
		if emailHasNonASCII(label) {
			continue // ERROR_PUNYCODE
		}
		if len(label)-4 > emailIDNMaxDecodePayloadSize {
			continue // ERROR_PUNYCODE
		}
		decoded, err := emailPunycodeDecode(label[4:])
		if err != nil {
			continue // ERROR_PUNYCODE
		}
		if decoded == "" || !emailHasNonASCII(decoded) {
			continue // ERROR_INVALID_ACE_LABEL
		}
		labels[i] = decoded
	}
	return labels
}

// emailHasNonASCII is preg_match('/[^\x00-\x7F]/', $s).
func emailHasNonASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return true
		}
	}
	return false
}

var errEmailPunycode = errors.New("punycode")

// emailPunycodeEncode is Idn::punycodeEncode().
func emailPunycodeEncode(input string) (string, error) {
	n := emailIDNInitialN
	delta := 0
	bias := emailIDNInitialBias
	codePoints := []rune(input)
	var output []byte

	for _, cp := range codePoints {
		if cp < 0x80 {
			output = append(output, byte(cp))
		}
	}

	h := len(output)
	b := h

	if b > 0 {
		output = append(output, '-')
	}

	for h < len(codePoints) {
		m := emailIDNMaxInt

		for _, cp := range codePoints {
			if int(cp) >= n && int(cp) < m {
				m = int(cp)
			}
		}

		if m-n > (emailIDNMaxInt-delta)/(h+1) {
			return "", errEmailPunycode // Integer overflow
		}

		delta += (m - n) * (h + 1)
		n = m

		for _, cp := range codePoints {
			if int(cp) < n {
				delta++
				if delta == 0 {
					return "", errEmailPunycode // Integer overflow
				}
			}

			if int(cp) == n {
				q := delta

				for k := emailIDNBase; ; k += emailIDNBase {
					t := emailPunycodeThreshold(k, bias)
					if q < t {
						break
					}
					qMinusT := q - t
					baseMinusT := emailIDNBase - t
					output = append(output, emailPunycodeEncodeDigit(t+qMinusT%baseMinusT))
					q = qMinusT / baseMinusT
				}

				output = append(output, emailPunycodeEncodeDigit(q))
				bias = emailPunycodeAdaptBias(delta, h+1, h == b)
				delta = 0
				h++
			}
		}

		delta++
		n++
	}

	return string(output), nil
}

// emailPunycodeDecode is Idn::punycodeDecode().
func emailPunycodeDecode(input string) (string, error) {
	n := emailIDNInitialN
	i := 0
	bias := emailIDNInitialBias
	b := strings.LastIndexByte(input, '-')
	if b < 0 {
		b = 0
	}
	var output []string

	for j := 0; j < b; j++ {
		if input[j] > 0x7F {
			return "", errEmailPunycode // Invalid input
		}
		output = append(output, input[j:j+1])
	}

	if b > 0 {
		b++
	}

	for in := b; in < len(input); {
		oldi := i
		w := 1

		for k := emailIDNBase; ; k += emailIDNBase {
			if in >= len(input) {
				return "", errEmailPunycode // Invalid input
			}
			digit := emailPunycodeBasicToDigit(input[in])
			in++
			if digit < 0 {
				return "", errEmailPunycode // Invalid input
			}
			if digit > (emailIDNMaxInt-i)/w {
				return "", errEmailPunycode // Integer overflow
			}
			i += digit * w

			t := emailPunycodeThreshold(k, bias)
			if digit < t {
				break
			}

			baseMinusT := emailIDNBase - t
			if w > emailIDNMaxInt/baseMinusT {
				return "", errEmailPunycode // Integer overflow
			}
			w *= baseMinusT
		}

		outPlusOne := len(output) + 1
		bias = emailPunycodeAdaptBias(i-oldi, outPlusOne, oldi == 0)

		if i/outPlusOne > emailIDNMaxInt-n {
			return "", errEmailPunycode // Integer overflow
		}
		n += i / outPlusOne
		i %= outPlusOne

		if n > 0x10FFFF || (n >= 0xD800 && n <= 0xDFFF) {
			return "", errEmailPunycode // Invalid code point
		}

		// array_splice($output, $i++, 0, [mb_chr($n, 'utf-8')])
		output = append(output, "")
		copy(output[i+1:], output[i:])
		output[i] = string(rune(n))
		i++
	}

	return strings.Join(output, ""), nil
}

// emailPunycodeThreshold is the t computation shared by encode and decode.
func emailPunycodeThreshold(k, bias int) int {
	switch {
	case k <= bias:
		return emailIDNTMin
	case k >= bias+emailIDNTMax:
		return emailIDNTMax
	default:
		return k - bias
	}
}

// emailPunycodeAdaptBias is Idn::adaptBias().
func emailPunycodeAdaptBias(delta, numPoints int, firstTime bool) int {
	if firstTime {
		delta /= emailIDNDamp
	} else {
		delta >>= 1
	}
	delta += delta / numPoints
	k := 0
	for delta > ((emailIDNBase-emailIDNTMin)*emailIDNTMax)>>1 {
		delta /= emailIDNBase - emailIDNTMin
		k += emailIDNBase
	}
	return k + (emailIDNBase-emailIDNTMin+1)*delta/(delta+emailIDNSkew)
}

// emailPunycodeEncodeDigit is Idn::encodeDigit($d, false).
func emailPunycodeEncodeDigit(d int) byte {
	if d < 26 {
		return byte(d + 22 + 75)
	}
	return byte(d + 22)
}

// emailPunycodeBasicToDigit is Idn::$basicToDigit.
func emailPunycodeBasicToDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c-'0') + 26
	case c >= 'A' && c <= 'Z':
		return int(c - 'A')
	case c >= 'a' && c <= 'z':
		return int(c - 'a')
	default:
		return -1
	}
}
