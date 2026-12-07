package utility

import (
	"encoding/binary"
	"hash/adler32"
	"hash/crc32"
)

// This file is PHP's gzcompress() and gzencode(): zlib's deflate, ported from zlib 1.2.13
// (deflate.c and trees.c) so that the output is byte for byte what PHP produces. Go's
// compress/flate makes valid streams too, but not zlib's bytes, and Drupal puts
// gzcompress() output in URLs (UrlHelper::compressQueryParameter() for the aggregate
// URLs' include parameter), where the bytes are visible.
//
// PHP's php_zlib_encode() calls deflateInit2(level, Z_DEFLATED, encoding, MAX_MEM_LEVEL,
// Z_DEFAULT_STRATEGY) and one deflate(Z_FINISH) with an output buffer large enough for the
// whole stream, so only what that path reaches is ported: the default strategy, window bits
// 15, memory level 9, and deflate_stored(), deflate_fast() and deflate_slow() by level.

// GzCompress is gzcompress($data, $level): the zlib format. level -1 is the default (6).
func GzCompress(data []byte, level int) []byte {
	return zlibDeflate(data, level, false)
}

// GzEncode is gzencode($data, $level): the gzip format, with no file name and modification
// time 0, OS code 3 (Unix), as PHP on Linux writes it.
func GzEncode(data []byte, level int) []byte {
	return zlibDeflate(data, level, true)
}

const (
	zMinMatch    = 3
	zMaxMatch    = 258
	zMinLookhead = zMaxMatch + zMinMatch + 1
	zTooFar      = 4096
	zWinInit     = zMaxMatch

	zLiterals  = 256
	zLengthCds = 29
	zLCodes    = zLiterals + 1 + zLengthCds
	zDCodes    = 30
	zBLCodes   = 19
	zHeapSize  = 2*zLCodes + 1
	zMaxBits   = 15
	zMaxBLBits = 7
	zEndBlock  = 256
	zRep3_6    = 16
	zRepz3_10  = 17
	zRepz11_   = 18

	zWBits    = 15
	zMemLevel = 9 // MAX_MEM_LEVEL
)

// zConfig is deflate.c's configuration_table entry.
type zConfig struct {
	goodLength, maxLazy, niceLength, maxChain int
	kind                                      int // 0 stored, 1 fast, 2 slow
}

var zConfigTable = [10]zConfig{
	{0, 0, 0, 0, 0},
	{4, 4, 8, 4, 1},
	{4, 5, 16, 8, 1},
	{4, 6, 32, 32, 1},
	{4, 4, 16, 16, 2},
	{8, 16, 32, 32, 2},
	{8, 16, 128, 128, 2},
	{8, 32, 128, 256, 2},
	{32, 128, 258, 1024, 2},
	{32, 258, 258, 4096, 2},
}

// ctData is trees.c's ct_data: fc is Freq or Code, dl is Dad or Len (C unions, which the
// algorithm relies on).
type ctData struct{ fc, dl uint16 }

type staticTreeDesc struct {
	staticTree []ctData
	extraBits  []int
	extraBase  int
	elems      int
	maxLength  int
}

type treeDesc struct {
	dynTree []ctData
	maxCode int
	stat    *staticTreeDesc
}

var (
	zExtraLBits  = []int{0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0}
	zExtraDBits  = []int{0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13}
	zExtraBLBits = []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 3, 7}
	zBLOrder     = []int{16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15}

	zStaticLTree [zLCodes + 2]ctData
	zStaticDTree [zDCodes]ctData
	zDistCode    [512]uint8
	zLengthCode  [zMaxMatch - zMinMatch + 1]uint8
	zBaseLength  [zLengthCds]int
	zBaseDist    [zDCodes]int

	zStaticLDesc  *staticTreeDesc
	zStaticDDesc  *staticTreeDesc
	zStaticBLDesc *staticTreeDesc
)

// init is tr_static_init().
func init() {
	length := 0
	var code int
	for code = 0; code < zLengthCds-1; code++ {
		zBaseLength[code] = length
		for n := 0; n < 1<<zExtraLBits[code]; n++ {
			zLengthCode[length] = uint8(code)
			length++
		}
	}
	// The length 258 (MAX_MATCH) has its own code, overwriting the last entry.
	zLengthCode[length-1] = uint8(code)
	dist := 0
	for code = 0; code < 16; code++ {
		zBaseDist[code] = dist
		for n := 0; n < 1<<zExtraDBits[code]; n++ {
			zDistCode[dist] = uint8(code)
			dist++
		}
	}
	dist >>= 7
	for ; code < zDCodes; code++ {
		zBaseDist[code] = dist << 7
		for n := 0; n < 1<<(zExtraDBits[code]-7); n++ {
			zDistCode[256+dist] = uint8(code)
			dist++
		}
	}
	var blCount [zMaxBits + 1]int
	n := 0
	for ; n <= 143; n++ {
		zStaticLTree[n].dl = 8
		blCount[8]++
	}
	for ; n <= 255; n++ {
		zStaticLTree[n].dl = 9
		blCount[9]++
	}
	for ; n <= 279; n++ {
		zStaticLTree[n].dl = 7
		blCount[7]++
	}
	for ; n <= 287; n++ {
		zStaticLTree[n].dl = 8
		blCount[8]++
	}
	genCodes(zStaticLTree[:], zLCodes+1, blCount[:])
	for n = 0; n < zDCodes; n++ {
		zStaticDTree[n].dl = 5
		zStaticDTree[n].fc = uint16(biReverse(n, 5))
	}
	zStaticLDesc = &staticTreeDesc{zStaticLTree[:], zExtraLBits, zLiterals + 1, zLCodes, zMaxBits}
	zStaticDDesc = &staticTreeDesc{zStaticDTree[:], zExtraDBits, 0, zDCodes, zMaxBits}
	zStaticBLDesc = &staticTreeDesc{nil, zExtraBLBits, 0, zBLCodes, zMaxBLBits}
}

func biReverse(code, length int) int {
	res := 0
	for {
		res |= code & 1
		code >>= 1
		res <<= 1
		length--
		if length <= 0 {
			break
		}
	}
	return res >> 1
}

// genCodes is gen_codes().
func genCodes(tree []ctData, maxCode int, blCount []int) {
	var nextCode [zMaxBits + 1]int
	code := 0
	for bits := 1; bits <= zMaxBits; bits++ {
		code = (code + blCount[bits-1]) << 1
		nextCode[bits] = code
	}
	for n := 0; n <= maxCode; n++ {
		length := int(tree[n].dl)
		if length == 0 {
			continue
		}
		tree[n].fc = uint16(biReverse(nextCode[length], length))
		nextCode[length]++
	}
}

// deflateState is deflate_state, with the input fully available and the output an
// unbounded buffer.
type deflateState struct {
	in     []byte
	inPos  int
	out    []byte
	bitBuf uint64
	bitN   uint

	cfg                                zConfig
	wSize, wMask, windowSize           int
	window                             []byte
	prev, head                         []uint16
	insH, hashMask, hashShift          int
	blockStart                         int
	matchLength, prevMatch, matchStart int
	matchAvailable                     bool
	strstart, lookahead, prevLength    int
	insert, highWater                  int
	maxChain, maxLazy, goodMatch, nice int
	dynLTree                           [zHeapSize]ctData
	dynDTree                           [2*zDCodes + 1]ctData
	blTree                             [2*zBLCodes + 1]ctData
	lDesc, dDesc, blDesc               treeDesc
	blCount                            [zMaxBits + 1]int
	heap                               [2*zLCodes + 1]int
	heapLen, heapMax                   int
	depth                              [2*zLCodes + 1]uint8
	symBuf                             []byte
	symNext, symEnd                    int
	optLen, staticLen                  uint64
	litBufsize                         int
	adler                              hashState
}

type hashState interface{ Write([]byte) (int, error) }

func zlibDeflate(data []byte, level int, gzip bool) []byte {
	if level < 0 || level > 9 {
		level = 6
	}
	s := &deflateState{in: data, cfg: zConfigTable[level]}
	s.wSize = 1 << zWBits
	s.wMask = s.wSize - 1
	hashBits := zMemLevel + 7
	hashSize := 1 << hashBits
	s.hashMask = hashSize - 1
	s.hashShift = (hashBits + zMinMatch - 1) / zMinMatch
	s.window = make([]byte, 2*s.wSize)
	s.prev = make([]uint16, s.wSize)
	s.head = make([]uint16, hashSize)
	s.litBufsize = 1 << (zMemLevel + 6)
	s.symBuf = make([]byte, s.litBufsize*3)
	s.symEnd = (s.litBufsize - 1) * 3

	// Header.
	if gzip {
		xfl := byte(0)
		if level == 9 {
			xfl = 2
		} else if level < 2 {
			xfl = 4
		}
		s.out = append(s.out, 0x1f, 0x8b, 8, 0, 0, 0, 0, 0, xfl, 3)
	} else {
		header := (8 + ((zWBits - 8) << 4)) << 8
		levelFlags := 0
		switch {
		case level < 2:
			levelFlags = 0
		case level < 6:
			levelFlags = 1
		case level == 6:
			levelFlags = 2
		default:
			levelFlags = 3
		}
		header |= levelFlags << 6
		header += 31 - header%31
		s.out = append(s.out, byte(header>>8), byte(header))
	}

	// _tr_init() and lm_init().
	s.lDesc = treeDesc{dynTree: s.dynLTree[:], stat: zStaticLDesc}
	s.dDesc = treeDesc{dynTree: s.dynDTree[:], stat: zStaticDDesc}
	s.blDesc = treeDesc{dynTree: s.blTree[:], stat: zStaticBLDesc}
	s.initBlock()
	s.windowSize = 2 * s.wSize
	s.maxLazy, s.goodMatch, s.nice, s.maxChain = s.cfg.maxLazy, s.cfg.goodLength, s.cfg.niceLength, s.cfg.maxChain
	s.matchLength, s.prevLength = zMinMatch-1, zMinMatch-1

	var sum hashState
	var a32 = adler32.New()
	var c32 = crc32.NewIEEE()
	if gzip {
		sum = c32
	} else {
		sum = a32
	}
	s.adler = sum

	switch s.cfg.kind {
	case 0:
		s.deflateStored()
	case 1:
		s.deflateFast()
	default:
		s.deflateSlow()
	}
	s.flushBits()
	if gzip {
		s.out = binary.LittleEndian.AppendUint32(s.out, c32.Sum32())
		s.out = binary.LittleEndian.AppendUint32(s.out, uint32(len(data)))
	} else {
		s.out = binary.BigEndian.AppendUint32(s.out, a32.Sum32())
	}
	return s.out
}

// sendBits writes length bits of value, least significant first (send_bits()).
func (s *deflateState) sendBits(value, length int) {
	s.bitBuf |= uint64(value) << s.bitN
	s.bitN += uint(length)
	for s.bitN >= 8 {
		s.out = append(s.out, byte(s.bitBuf))
		s.bitBuf >>= 8
		s.bitN -= 8
	}
}

// flushBits is bi_windup(): the last bits, padded to a byte.
func (s *deflateState) flushBits() {
	if s.bitN > 0 {
		s.out = append(s.out, byte(s.bitBuf))
	}
	s.bitBuf, s.bitN = 0, 0
}

func (s *deflateState) maxDist() int { return s.wSize - zMinLookhead }

func (s *deflateState) updateHash(h int, c byte) int {
	return ((h << s.hashShift) ^ int(c)) & s.hashMask
}

// insertString is INSERT_STRING(): returns the previous head of the hash chain.
func (s *deflateState) insertString(str int) int {
	s.insH = s.updateHash(s.insH, s.window[str+zMinMatch-1])
	h := int(s.head[s.insH])
	s.prev[str&s.wMask] = uint16(h)
	s.head[s.insH] = uint16(str)
	return h
}

// slideHash is slide_hash().
func (s *deflateState) slideHash() {
	for i, m := range s.head {
		if int(m) >= s.wSize {
			s.head[i] = uint16(int(m) - s.wSize)
		} else {
			s.head[i] = 0
		}
	}
	for i, m := range s.prev {
		if int(m) >= s.wSize {
			s.prev[i] = uint16(int(m) - s.wSize)
		} else {
			s.prev[i] = 0
		}
	}
}

// readBuf is read_buf().
func (s *deflateState) readBuf(at, size int) int {
	n := min(len(s.in)-s.inPos, size)
	if n == 0 {
		return 0
	}
	chunk := s.in[s.inPos : s.inPos+n]
	copy(s.window[at:], chunk)
	s.adler.Write(chunk)
	s.inPos += n
	return n
}

// fillWindow is fill_window().
func (s *deflateState) fillWindow() {
	wsize := s.wSize
	for {
		more := s.windowSize - s.lookahead - s.strstart
		if s.strstart >= wsize+s.maxDist() {
			copy(s.window[:wsize-more], s.window[wsize:wsize+wsize-more])
			s.matchStart -= wsize
			s.strstart -= wsize
			s.blockStart -= wsize
			if s.insert > s.strstart {
				s.insert = s.strstart
			}
			s.slideHash()
			more += wsize
		}
		if s.inPos == len(s.in) {
			break
		}
		n := s.readBuf(s.strstart+s.lookahead, more)
		s.lookahead += n
		if s.lookahead+s.insert >= zMinMatch {
			str := s.strstart - s.insert
			s.insH = int(s.window[str])
			s.insH = s.updateHash(s.insH, s.window[str+1])
			for s.insert > 0 {
				s.insH = s.updateHash(s.insH, s.window[str+zMinMatch-1])
				s.prev[str&s.wMask] = s.head[s.insH]
				s.head[s.insH] = uint16(str)
				str++
				s.insert--
				if s.lookahead+s.insert < zMinMatch {
					break
				}
			}
		}
		if !(s.lookahead < zMinLookhead && s.inPos < len(s.in)) {
			break
		}
	}
	if s.highWater < s.windowSize {
		curr := s.strstart + s.lookahead
		if s.highWater < curr {
			init := min(s.windowSize-curr, zWinInit)
			clear(s.window[curr : curr+init])
			s.highWater = curr + init
		} else if s.highWater < curr+zWinInit {
			init := min(curr+zWinInit-s.highWater, s.windowSize-s.highWater)
			clear(s.window[s.highWater : s.highWater+init])
			s.highWater += init
		}
	}
}

// longestMatch is longest_match() (the portable version, without UNALIGNED_OK).
func (s *deflateState) longestMatch(curMatch int) int {
	chainLength := s.maxChain
	w := s.window
	scan := s.strstart
	bestLen := s.prevLength
	niceMatch := s.nice
	limit := 0
	if s.strstart > s.maxDist() {
		limit = s.strstart - s.maxDist()
	}
	strend := s.strstart + zMaxMatch
	scanEnd1 := w[scan+bestLen-1]
	scanEnd := w[scan+bestLen]
	if s.prevLength >= s.goodMatch {
		chainLength >>= 2
	}
	if niceMatch > s.lookahead {
		niceMatch = s.lookahead
	}
	for {
		match := curMatch
		if w[match+bestLen] == scanEnd && w[match+bestLen-1] == scanEnd1 && w[match] == w[scan] && w[match+1] == w[scan+1] {
			sc, m := scan+2, match+2
			for {
				stop := false
				for k := 0; k < 8; k++ {
					sc++
					m++
					if w[sc] != w[m] {
						stop = true
						break
					}
				}
				if stop || sc >= strend {
					break
				}
			}
			length := zMaxMatch - (strend - sc)
			if length > bestLen {
				s.matchStart = curMatch
				bestLen = length
				if length >= niceMatch {
					break
				}
				scanEnd1 = w[scan+bestLen-1]
				scanEnd = w[scan+bestLen]
			}
		}
		curMatch = int(s.prev[curMatch&s.wMask])
		if curMatch <= limit {
			break
		}
		chainLength--
		if chainLength == 0 {
			break
		}
	}
	if bestLen <= s.lookahead {
		return bestLen
	}
	return s.lookahead
}

// tallyLit is _tr_tally_lit(): reports whether the block is full.
func (s *deflateState) tallyLit(c byte) bool {
	s.symBuf[s.symNext] = 0
	s.symBuf[s.symNext+1] = 0
	s.symBuf[s.symNext+2] = c
	s.symNext += 3
	s.dynLTree[c].fc++
	return s.symNext == s.symEnd
}

// tallyDist is _tr_tally_dist().
func (s *deflateState) tallyDist(dist, length int) bool {
	s.symBuf[s.symNext] = byte(dist)
	s.symBuf[s.symNext+1] = byte(dist >> 8)
	s.symBuf[s.symNext+2] = byte(length)
	s.symNext += 3
	dist--
	s.dynLTree[int(zLengthCode[length])+zLiterals+1].fc++
	s.dynDTree[dCode(dist)].fc++
	return s.symNext == s.symEnd
}

func dCode(dist int) int {
	if dist < 256 {
		return int(zDistCode[dist])
	}
	return int(zDistCode[256+(dist>>7)])
}

// flushBlock is FLUSH_BLOCK_ONLY().
func (s *deflateState) flushBlock(last bool) {
	var buf []byte
	if s.blockStart >= 0 {
		buf = s.window[s.blockStart:s.strstart]
	}
	s.trFlushBlock(buf, s.blockStart >= 0, s.strstart-s.blockStart, last)
	s.blockStart = s.strstart
}

// deflateStored is deflate_stored() for level 0 with the whole input at once and room for
// the whole output: stored blocks of at most 65535 bytes.
func (s *deflateState) deflateStored() {
	data := s.in
	s.adler.Write(data)
	s.inPos = len(data)
	for {
		n := min(len(data), 65535)
		last := n == len(data)
		s.trStoredBlock(data[:n], last)
		data = data[n:]
		if last {
			return
		}
	}
}

// deflateFast is deflate_fast() with flush Z_FINISH.
func (s *deflateState) deflateFast() {
	for {
		if s.lookahead < zMinLookhead {
			s.fillWindow()
			if s.lookahead == 0 {
				break
			}
		}
		hashHead := 0
		if s.lookahead >= zMinMatch {
			hashHead = s.insertString(s.strstart)
		}
		if hashHead != 0 && s.strstart-hashHead <= s.maxDist() {
			s.matchLength = s.longestMatch(hashHead)
		}
		var bflush bool
		if s.matchLength >= zMinMatch {
			bflush = s.tallyDist(s.strstart-s.matchStart, s.matchLength-zMinMatch)
			s.lookahead -= s.matchLength
			if s.matchLength <= s.maxLazy && s.lookahead >= zMinMatch {
				s.matchLength--
				for {
					s.strstart++
					s.insertString(s.strstart)
					s.matchLength--
					if s.matchLength == 0 {
						break
					}
				}
				s.strstart++
			} else {
				s.strstart += s.matchLength
				s.matchLength = 0
				s.insH = int(s.window[s.strstart])
				s.insH = s.updateHash(s.insH, s.window[s.strstart+1])
			}
		} else {
			bflush = s.tallyLit(s.window[s.strstart])
			s.lookahead--
			s.strstart++
		}
		if bflush {
			s.flushBlock(false)
		}
	}
	s.insert = min(s.strstart, zMinMatch-1)
	s.flushBlock(true)
}

// deflateSlow is deflate_slow() with flush Z_FINISH.
func (s *deflateState) deflateSlow() {
	for {
		if s.lookahead < zMinLookhead {
			s.fillWindow()
			if s.lookahead == 0 {
				break
			}
		}
		hashHead := 0
		if s.lookahead >= zMinMatch {
			hashHead = s.insertString(s.strstart)
		}
		s.prevLength, s.prevMatch = s.matchLength, s.matchStart
		s.matchLength = zMinMatch - 1
		if hashHead != 0 && s.prevLength < s.maxLazy && s.strstart-hashHead <= s.maxDist() {
			s.matchLength = s.longestMatch(hashHead)
			if s.matchLength <= 5 && s.matchLength == zMinMatch && s.strstart-s.matchStart > zTooFar {
				s.matchLength = zMinMatch - 1
			}
		}
		if s.prevLength >= zMinMatch && s.matchLength <= s.prevLength {
			maxInsert := s.strstart + s.lookahead - zMinMatch
			bflush := s.tallyDist(s.strstart-1-s.prevMatch, s.prevLength-zMinMatch)
			s.lookahead -= s.prevLength - 1
			s.prevLength -= 2
			for {
				s.strstart++
				if s.strstart <= maxInsert {
					s.insertString(s.strstart)
				}
				s.prevLength--
				if s.prevLength == 0 {
					break
				}
			}
			s.matchAvailable = false
			s.matchLength = zMinMatch - 1
			s.strstart++
			if bflush {
				s.flushBlock(false)
			}
		} else if s.matchAvailable {
			if s.tallyLit(s.window[s.strstart-1]) {
				s.flushBlock(false)
			}
			s.strstart++
			s.lookahead--
		} else {
			s.matchAvailable = true
			s.strstart++
			s.lookahead--
		}
	}
	if s.matchAvailable {
		s.tallyLit(s.window[s.strstart-1])
		s.matchAvailable = false
	}
	s.insert = min(s.strstart, zMinMatch-1)
	s.flushBlock(true)
}

// initBlock is init_block().
func (s *deflateState) initBlock() {
	for n := 0; n < zLCodes; n++ {
		s.dynLTree[n].fc = 0
	}
	for n := 0; n < zDCodes; n++ {
		s.dynDTree[n].fc = 0
	}
	for n := 0; n < zBLCodes; n++ {
		s.blTree[n].fc = 0
	}
	s.dynLTree[zEndBlock].fc = 1
	s.optLen, s.staticLen = 0, 0
	s.symNext = 0
}

func smaller(tree []ctData, n, m int, depth []uint8) bool {
	return tree[n].fc < tree[m].fc || (tree[n].fc == tree[m].fc && depth[n] <= depth[m])
}

// pqdownheap is pqdownheap().
func (s *deflateState) pqdownheap(tree []ctData, k int) {
	v := s.heap[k]
	j := k << 1
	for j <= s.heapLen {
		if j < s.heapLen && smaller(tree, s.heap[j+1], s.heap[j], s.depth[:]) {
			j++
		}
		if smaller(tree, v, s.heap[j], s.depth[:]) {
			break
		}
		s.heap[k] = s.heap[j]
		k = j
		j <<= 1
	}
	s.heap[k] = v
}

// genBitlen is gen_bitlen().
func (s *deflateState) genBitlen(desc *treeDesc) {
	tree := desc.dynTree
	maxCode := desc.maxCode
	stree := desc.stat.staticTree
	extra := desc.stat.extraBits
	base := desc.stat.extraBase
	maxLength := desc.stat.maxLength
	overflow := 0
	for bits := 0; bits <= zMaxBits; bits++ {
		s.blCount[bits] = 0
	}
	tree[s.heap[s.heapMax]].dl = 0
	h := s.heapMax + 1
	for ; h < zHeapSize; h++ {
		n := s.heap[h]
		bits := int(tree[tree[n].dl].dl) + 1
		if bits > maxLength {
			bits = maxLength
			overflow++
		}
		tree[n].dl = uint16(bits)
		if n > maxCode {
			continue
		}
		s.blCount[bits]++
		xbits := 0
		if n >= base {
			xbits = extra[n-base]
		}
		f := uint64(tree[n].fc)
		s.optLen += f * uint64(bits+xbits)
		if stree != nil {
			s.staticLen += f * uint64(int(stree[n].dl)+xbits)
		}
	}
	if overflow == 0 {
		return
	}
	for {
		bits := maxLength - 1
		for s.blCount[bits] == 0 {
			bits--
		}
		s.blCount[bits]--
		s.blCount[bits+1] += 2
		s.blCount[maxLength]--
		overflow -= 2
		if overflow <= 0 {
			break
		}
	}
	for bits := maxLength; bits != 0; bits-- {
		n := s.blCount[bits]
		for n != 0 {
			h--
			m := s.heap[h]
			if m > maxCode {
				continue
			}
			if int(tree[m].dl) != bits {
				s.optLen += uint64(bits-int(tree[m].dl)) * uint64(tree[m].fc)
				tree[m].dl = uint16(bits)
			}
			n--
		}
	}
}

// buildTree is build_tree().
func (s *deflateState) buildTree(desc *treeDesc) {
	tree := desc.dynTree
	stree := desc.stat.staticTree
	elems := desc.stat.elems
	maxCode := -1
	s.heapLen, s.heapMax = 0, zHeapSize
	for n := 0; n < elems; n++ {
		if tree[n].fc != 0 {
			s.heapLen++
			s.heap[s.heapLen] = n
			maxCode = n
			s.depth[n] = 0
		} else {
			tree[n].dl = 0
		}
	}
	for s.heapLen < 2 {
		node := 0
		if maxCode < 2 {
			maxCode++
			node = maxCode
		}
		s.heapLen++
		s.heap[s.heapLen] = node
		tree[node].fc = 1
		s.depth[node] = 0
		s.optLen--
		if stree != nil {
			s.staticLen -= uint64(stree[node].dl)
		}
	}
	desc.maxCode = maxCode
	for n := s.heapLen / 2; n >= 1; n-- {
		s.pqdownheap(tree, n)
	}
	node := elems
	for {
		// pqremove
		n := s.heap[1]
		s.heap[1] = s.heap[s.heapLen]
		s.heapLen--
		s.pqdownheap(tree, 1)
		m := s.heap[1]
		s.heapMax--
		s.heap[s.heapMax] = n
		s.heapMax--
		s.heap[s.heapMax] = m
		tree[node].fc = tree[n].fc + tree[m].fc
		d := s.depth[n]
		if s.depth[m] > d {
			d = s.depth[m]
		}
		s.depth[node] = d + 1
		tree[n].dl = uint16(node)
		tree[m].dl = uint16(node)
		s.heap[1] = node
		node++
		s.pqdownheap(tree, 1)
		if s.heapLen < 2 {
			break
		}
	}
	s.heapMax--
	s.heap[s.heapMax] = s.heap[1]
	s.genBitlen(desc)
	genCodes(tree, maxCode, s.blCount[:])
}

// scanTree is scan_tree().
func (s *deflateState) scanTree(tree []ctData, maxCode int) {
	prevlen := -1
	nextlen := int(tree[0].dl)
	count := 0
	maxCount, minCount := 7, 4
	if nextlen == 0 {
		maxCount, minCount = 138, 3
	}
	tree[maxCode+1].dl = 0xffff
	for n := 0; n <= maxCode; n++ {
		curlen := nextlen
		nextlen = int(tree[n+1].dl)
		count++
		if count < maxCount && curlen == nextlen {
			continue
		} else if count < minCount {
			s.blTree[curlen].fc += uint16(count)
		} else if curlen != 0 {
			if curlen != prevlen {
				s.blTree[curlen].fc++
			}
			s.blTree[zRep3_6].fc++
		} else if count <= 10 {
			s.blTree[zRepz3_10].fc++
		} else {
			s.blTree[zRepz11_].fc++
		}
		count = 0
		prevlen = curlen
		if nextlen == 0 {
			maxCount, minCount = 138, 3
		} else if curlen == nextlen {
			maxCount, minCount = 6, 3
		} else {
			maxCount, minCount = 7, 4
		}
	}
}

func (s *deflateState) sendCode(c int, tree []ctData) {
	s.sendBits(int(tree[c].fc), int(tree[c].dl))
}

// sendTree is send_tree().
func (s *deflateState) sendTree(tree []ctData, maxCode int) {
	prevlen := -1
	nextlen := int(tree[0].dl)
	count := 0
	maxCount, minCount := 7, 4
	if nextlen == 0 {
		maxCount, minCount = 138, 3
	}
	for n := 0; n <= maxCode; n++ {
		curlen := nextlen
		nextlen = int(tree[n+1].dl)
		count++
		if count < maxCount && curlen == nextlen {
			continue
		} else if count < minCount {
			for {
				s.sendCode(curlen, s.blTree[:])
				count--
				if count == 0 {
					break
				}
			}
		} else if curlen != 0 {
			if curlen != prevlen {
				s.sendCode(curlen, s.blTree[:])
				count--
			}
			s.sendCode(zRep3_6, s.blTree[:])
			s.sendBits(count-3, 2)
		} else if count <= 10 {
			s.sendCode(zRepz3_10, s.blTree[:])
			s.sendBits(count-3, 3)
		} else {
			s.sendCode(zRepz11_, s.blTree[:])
			s.sendBits(count-11, 7)
		}
		count = 0
		prevlen = curlen
		if nextlen == 0 {
			maxCount, minCount = 138, 3
		} else if curlen == nextlen {
			maxCount, minCount = 6, 3
		} else {
			maxCount, minCount = 7, 4
		}
	}
}

// buildBLTree is build_bl_tree().
func (s *deflateState) buildBLTree() int {
	s.scanTree(s.dynLTree[:], s.lDesc.maxCode)
	s.scanTree(s.dynDTree[:], s.dDesc.maxCode)
	s.buildTree(&s.blDesc)
	maxBLIndex := zBLCodes - 1
	for ; maxBLIndex >= 3; maxBLIndex-- {
		if s.blTree[zBLOrder[maxBLIndex]].dl != 0 {
			break
		}
	}
	s.optLen += 3*uint64(maxBLIndex+1) + 5 + 5 + 4
	return maxBLIndex
}

// sendAllTrees is send_all_trees().
func (s *deflateState) sendAllTrees(lcodes, dcodes, blcodes int) {
	s.sendBits(lcodes-257, 5)
	s.sendBits(dcodes-1, 5)
	s.sendBits(blcodes-4, 4)
	for rank := 0; rank < blcodes; rank++ {
		s.sendBits(int(s.blTree[zBLOrder[rank]].dl), 3)
	}
	s.sendTree(s.dynLTree[:], lcodes-1)
	s.sendTree(s.dynDTree[:], dcodes-1)
}

// compressBlock is compress_block().
func (s *deflateState) compressBlock(ltree, dtree []ctData) {
	for sx := 0; sx < s.symNext; sx += 3 {
		dist := int(s.symBuf[sx]) | int(s.symBuf[sx+1])<<8
		lc := int(s.symBuf[sx+2])
		if dist == 0 {
			s.sendCode(lc, ltree)
			continue
		}
		code := int(zLengthCode[lc])
		s.sendCode(code+zLiterals+1, ltree)
		if extra := zExtraLBits[code]; extra != 0 {
			s.sendBits(lc-zBaseLength[code], extra)
		}
		dist--
		code = dCode(dist)
		s.sendCode(code, dtree)
		if extra := zExtraDBits[code]; extra != 0 {
			s.sendBits(dist-zBaseDist[code], extra)
		}
	}
	s.sendCode(zEndBlock, ltree)
}

// trStoredBlock is _tr_stored_block().
func (s *deflateState) trStoredBlock(buf []byte, last bool) {
	l := 0
	if last {
		l = 1
	}
	s.sendBits(l, 3) // STORED_BLOCK is 0
	s.flushBits()
	n := len(buf)
	s.out = append(s.out, byte(n), byte(n>>8), byte(^n), byte(^n>>8))
	s.out = append(s.out, buf...)
}

// trFlushBlock is _tr_flush_block().
func (s *deflateState) trFlushBlock(buf []byte, haveBuf bool, storedLen int, last bool) {
	s.buildTree(&s.lDesc)
	s.buildTree(&s.dDesc)
	maxBLIndex := s.buildBLTree()
	optLenb := (s.optLen + 3 + 7) >> 3
	staticLenb := (s.staticLen + 3 + 7) >> 3
	if staticLenb <= optLenb {
		optLenb = staticLenb
	}
	l := 0
	if last {
		l = 1
	}
	if uint64(storedLen)+4 <= optLenb && haveBuf {
		s.trStoredBlock(buf, last)
	} else if staticLenb == optLenb {
		s.sendBits(2+l, 3) // STATIC_TREES<<1
		s.compressBlock(zStaticLTree[:], zStaticDTree[:])
	} else {
		s.sendBits(4+l, 3) // DYN_TREES<<1
		s.sendAllTrees(s.lDesc.maxCode+1, s.dDesc.maxCode+1, maxBLIndex+1)
		s.compressBlock(s.dynLTree[:], s.dynDTree[:])
	}
	s.initBlock()
	if last {
		s.flushBits()
	}
}
