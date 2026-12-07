// Ported from timelib's parse_iso_intervals.re (php-src ext/date/lib, PHP 8.4, MIT licensed, by
// Derick Rethans): timelib_strtointerval(), the parser behind `new \DateInterval($spec)`.

package datetime

import (
	"regexp"
)

// The re2c definitions of parse_iso_intervals.re.
var (
	ivNumber   = `[0-9]+`
	ivHour24lz = `(?:[01][0-9]|2[0-4])`
	ivMinutelz = `[0-5][0-9]`
	ivMonthlz  = `(?:0[1-9]|1[0-2])`
	ivMonthlzz = `(?:0[0-9]|1[0-2])`
	ivDaylz    = `(?:0[1-9]|[1-2][0-9]|3[01])`
	ivDaylzz   = `(?:0[0-9]|[1-2][0-9]|3[01])`
	ivYear4    = `[0-9]{4}`

	ivRules = []struct {
		re   *regexp.Regexp
		kind int
	}{
		{regexp.MustCompile(`^R` + ivNumber), ivRecurrences},
		{regexp.MustCompile(`^` + ivYear4 + ivMonthlz + ivDaylz + `T` + ivHour24lz + ivMinutelz + ivMinutelz + `Z`), ivDate},
		{regexp.MustCompile(`^` + ivYear4 + `-` + ivMonthlz + `-` + ivDaylz + `T` + ivHour24lz + `:` + ivMinutelz + `:` + ivMinutelz + `Z`), ivDate},
		{regexp.MustCompile(`^P(?:` + ivNumber + `Y)?(?:` + ivNumber + `M)?(?:` + ivNumber + `W)?(?:` + ivNumber + `D)?(?:T(?:` + ivNumber + `H)?(?:` + ivNumber + `M)?(?:` + ivNumber + `S)?)?`), ivPeriod},
		{regexp.MustCompile(`^P` + ivYear4 + `-` + ivMonthlzz + `-` + ivDaylzz + `T` + ivHour24lz + `:` + ivMinutelz + `:` + ivMinutelz), ivCombined},
		{regexp.MustCompile(`^[ .,\t/]`), ivSkip},
		{regexp.MustCompile(`^[\x00\n]`), ivSkip},
	}
)

const (
	ivRecurrences = iota
	ivDate
	ivPeriod
	ivCombined
	ivSkip
)

func init() {
	for _, r := range ivRules {
		r.re.Longest()
	}
}

// getUnsignedNr is parse_iso_intervals.re's timelib_get_unsigned_nr().
func getUnsignedNr(tok []byte, p *int, maxLength int) int64 {
	dir := int64(1)
	for (tok[*p] < '0' || tok[*p] > '9') && tok[*p] != '+' && tok[*p] != '-' {
		if tok[*p] == 0 {
			return tlUnset
		}
		*p++
	}
	for tok[*p] == '+' || tok[*p] == '-' {
		if tok[*p] == '-' {
			dir *= -1
		}
		*p++
	}
	return dir * getNr(tok, p, maxLength)
}

// isoInterval is the result of timelib_strtointerval().
type isoInterval struct {
	begin, end         *tlTime
	period             *relTime
	haveBegin, haveEnd bool
	errors             int
}

// strtointerval is timelib_strtointerval().
func strtointerval(spec string) isoInterval {
	var res isoInterval
	start, end := 0, len(spec)-1
	if len(spec) > 0 {
		for start < end && isCSpace(spec[start]) {
			start++
		}
		for end > start && isCSpace(spec[end]) {
			end--
		}
	}
	if end-start < 0 {
		res.errors++ // "Empty string"
		return res
	}
	str := append([]byte(spec[start:end+1]), make([]byte, 32)...)
	n := end + 1 - start
	newTime := func() *tlTime {
		return &tlTime{y: tlUnset, m: tlUnset, d: tlUnset, h: tlUnset, i: tlUnset, s: tlUnset, zoneType: zoneTypeOffset}
	}
	res.begin, res.end = newTime(), newTime()
	period := &relTime{}
	havePeriod, haveDate := false, false
	text := string(str)
	for cur := 0; cur < n; {
		best, bestLen := -1, 0
		for i, r := range ivRules {
			if loc := r.re.FindStringIndex(text[cur:]); loc != nil && loc[1] > bestLen {
				best, bestLen = i, loc[1]
			}
		}
		if best < 0 {
			res.errors++ // "Unexpected character"
			cur++
			continue
		}
		tok := append(append([]byte(nil), str[cur:cur+bestLen]...), 0, 0, 0, 0)
		cur += bestLen
		p := 0
		switch ivRules[best].kind {
		case ivRecurrences:
			// Recurrences only matter to DatePeriod.
		case ivDate:
			current := res.begin
			if haveDate || havePeriod {
				current = res.end
				res.haveEnd = true
			} else {
				res.haveBegin = true
			}
			current.y = getNr(tok, &p, 4)
			current.m = getNr(tok, &p, 2)
			current.d = getNr(tok, &p, 2)
			current.h = getNr(tok, &p, 2)
			current.i = getNr(tok, &p, 2)
			current.s = getNr(tok, &p, 2)
			haveDate = true
		case ivPeriod:
			inTime := false
			p++
			for {
				if tok[p] == 'T' {
					inTime = true
					p++
				}
				if tok[p] == 0 {
					res.errors++ // "Missing expected time part"
					break
				}
				nr := getUnsignedNr(tok, &p, 12)
				switch tok[p] {
				case 'Y':
					period.y = nr
				case 'W':
					period.d += nr * 7
				case 'D':
					period.d += nr
				case 'H':
					period.h = nr
				case 'S':
					period.s = nr
				case 'M':
					if inTime {
						period.i = nr
					} else {
						period.m = nr
					}
				default:
					res.errors++ // "Undefined period specifier"
				}
				p++
				if res.errors > 0 || tok[p] == 0 {
					break
				}
			}
			havePeriod = true
		case ivCombined:
			period.y = getUnsignedNr(tok, &p, 4)
			p++
			period.m = getUnsignedNr(tok, &p, 2)
			p++
			period.d = getUnsignedNr(tok, &p, 2)
			p++
			period.h = getUnsignedNr(tok, &p, 2)
			p++
			period.i = getUnsignedNr(tok, &p, 2)
			p++
			period.s = getUnsignedNr(tok, &p, 2)
			havePeriod = true
		}
	}
	if havePeriod {
		res.period = period
	}
	return res
}
