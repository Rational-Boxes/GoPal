package utility

import (
	"encoding/binary"
	"encoding/hex"
	"math/bits"
)

// HashXXH64 is hash('xxh64', $data) (and hash_file('xxh64', ...) of a file's bytes): XXH64
// with seed 0, as 16 hexadecimal digits in the canonical big-endian order.
func HashXXH64(data []byte) string {
	var out [8]byte
	binary.BigEndian.PutUint64(out[:], xxh64(data, 0))
	return hex.EncodeToString(out[:])
}

const (
	xxhPrime1 uint64 = 11400714785074694791
	xxhPrime2 uint64 = 14029467366897019727
	xxhPrime3 uint64 = 1609587929392839161
	xxhPrime4 uint64 = 9650029242287828579
	xxhPrime5 uint64 = 2870177450012600261
)

func xxhRound(acc, input uint64) uint64 {
	acc += input * xxhPrime2
	acc = bits.RotateLeft64(acc, 31)
	return acc * xxhPrime1
}

func xxhMergeRound(acc, val uint64) uint64 {
	acc ^= xxhRound(0, val)
	return acc*xxhPrime1 + xxhPrime4
}

// xxh64 is the XXH64 algorithm (xxHash specification, version 0.1.1).
func xxh64(p []byte, seed uint64) uint64 {
	n := len(p)
	var h uint64
	if n >= 32 {
		v1 := seed + xxhPrime1 + xxhPrime2
		v2 := seed + xxhPrime2
		v3 := seed
		v4 := seed - xxhPrime1
		for len(p) >= 32 {
			v1 = xxhRound(v1, binary.LittleEndian.Uint64(p[0:]))
			v2 = xxhRound(v2, binary.LittleEndian.Uint64(p[8:]))
			v3 = xxhRound(v3, binary.LittleEndian.Uint64(p[16:]))
			v4 = xxhRound(v4, binary.LittleEndian.Uint64(p[24:]))
			p = p[32:]
		}
		h = bits.RotateLeft64(v1, 1) + bits.RotateLeft64(v2, 7) + bits.RotateLeft64(v3, 12) + bits.RotateLeft64(v4, 18)
		h = xxhMergeRound(h, v1)
		h = xxhMergeRound(h, v2)
		h = xxhMergeRound(h, v3)
		h = xxhMergeRound(h, v4)
	} else {
		h = seed + xxhPrime5
	}
	h += uint64(n)
	for len(p) >= 8 {
		h ^= xxhRound(0, binary.LittleEndian.Uint64(p))
		h = bits.RotateLeft64(h, 27)*xxhPrime1 + xxhPrime4
		p = p[8:]
	}
	if len(p) >= 4 {
		h ^= uint64(binary.LittleEndian.Uint32(p)) * xxhPrime1
		h = bits.RotateLeft64(h, 23)*xxhPrime2 + xxhPrime3
		p = p[4:]
	}
	for _, c := range p {
		h ^= uint64(c) * xxhPrime5
		h = bits.RotateLeft64(h, 11) * xxhPrime1
	}
	h ^= h >> 33
	h *= xxhPrime2
	h ^= h >> 29
	h *= xxhPrime3
	h ^= h >> 32
	return h
}
