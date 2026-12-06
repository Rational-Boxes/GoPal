package phparray

// NatCompare is PHP's strnatcmp() (caseInsensitive false) or strnatcasecmp() (true), as
// used by sort flags SORT_NATURAL and SORT_NATURAL | SORT_FLAG_CASE. It ports php-src's
// strnatcmp_ex(): leading zeros at the very start are skipped, whitespace runs are skipped,
// digit runs compare by value ("img12" > "img10" > "img2"), and runs starting with "0"
// compare as fractions, left-aligned. Case folding is ASCII only, as C's toupper() in the
// "C" locale.
func NatCompare(a, b string, caseInsensitive bool) int {
	if len(a) == 0 || len(b) == 0 {
		switch {
		case len(a) == len(b):
			return 0
		case len(a) > len(b):
			return 1
		}
		return -1
	}
	at := func(s string, i int) byte {
		if i < len(s) {
			return s[i]
		}
		return 0 // php-src reads the terminating NUL
	}
	ai, bi := 0, 0
	leading := true
	for {
		ca, cb := at(a, ai), at(b, bi)

		// Skip over leading zeros.
		for leading && ca == '0' && ai+1 < len(a) && isDigit(a[ai+1]) {
			ai++
			ca = a[ai]
		}
		for leading && cb == '0' && bi+1 < len(b) && isDigit(b[bi+1]) {
			bi++
			cb = b[bi]
		}
		leading = false

		// Skip consecutive whitespace.
		for isSpace(ca) {
			ai++
			ca = at(a, ai)
		}
		for isSpace(cb) {
			bi++
			cb = at(b, bi)
		}

		// Process a run of digits.
		if isDigit(ca) && isDigit(cb) {
			var result int
			if ca == '0' || cb == '0' {
				result = compareLeft(a, &ai, b, &bi)
			} else {
				result = compareRight(a, &ai, b, &bi)
			}
			switch {
			case result != 0:
				return result
			case ai == len(a) && bi == len(b):
				return 0
			case ai == len(a):
				return -1
			case bi == len(b):
				return 1
			}
			ca, cb = a[ai], b[bi]
		}

		if caseInsensitive {
			ca, cb = toUpper(ca), toUpper(cb)
		}
		switch {
		case ca < cb:
			return -1
		case ca > cb:
			return 1
		}

		ai++
		bi++
		switch {
		case ai >= len(a) && bi >= len(b):
			return 0
		case ai >= len(a):
			return -1
		case bi >= len(b):
			return 1
		}
	}
}

// compareRight compares two right-aligned digit runs: the longer run wins; otherwise the
// first differing digit decides.
func compareRight(a string, ai *int, b string, bi *int) int {
	bias := 0
	for ; ; *ai, *bi = *ai+1, *bi+1 {
		aEnd := *ai >= len(a) || !isDigit(a[*ai])
		bEnd := *bi >= len(b) || !isDigit(b[*bi])
		switch {
		case aEnd && bEnd:
			return bias
		case aEnd:
			return -1
		case bEnd:
			return 1
		case a[*ai] < b[*bi]:
			if bias == 0 {
				bias = -1
			}
		case a[*ai] > b[*bi]:
			if bias == 0 {
				bias = 1
			}
		}
	}
}

// compareLeft compares two left-aligned digit runs (fractional parts): the first
// differing digit decides.
func compareLeft(a string, ai *int, b string, bi *int) int {
	for ; ; *ai, *bi = *ai+1, *bi+1 {
		aEnd := *ai >= len(a) || !isDigit(a[*ai])
		bEnd := *bi >= len(b) || !isDigit(b[*bi])
		switch {
		case aEnd && bEnd:
			return 0
		case aEnd:
			return -1
		case bEnd:
			return 1
		case a[*ai] < b[*bi]:
			return -1
		case a[*ai] > b[*bi]:
			return 1
		}
	}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// isSpace is C's isspace() in the "C" locale.
func isSpace(c byte) bool { return c == ' ' || (c >= '\t' && c <= '\r') }

func toUpper(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 'a' + 'A'
	}
	return c
}
