package faker

import (
	"crypto/rand"
	"encoding/binary"
	"math"
)

const (
	// MTGetRandMax matches PHP's mt_getrandmax() value (2^31 - 1).
	MTGetRandMax int64 = 2147483647

	mtN          = 624
	mtM          = 397
	mtMatrixA    = 0x9908b0df
	mtUpperMask  = 0x80000000
	mtLowerMask  = 0x7fffffff
	mtInitFactor = 1812433253
)

// MT19937 implements the 32-bit Mersenne Twister (Matsumoto & Nishimura, 1998/2002)
// reproducing the observable output of PHP's mt_srand / mt_rand in MT_RAND_MT19937 mode
// (the default in FakerPHP on PHP 8.3+).
//
// An MT19937 is not safe for concurrent use without external synchronization.
//
// PHP equivalent: mt_srand($seed, MT_RAND_MT19937) and mt_rand().
type MT19937 struct {
	state [mtN]uint32
	index int
}

// NewMT19937 returns a new [MT19937] seeded with seed, matching
// mt_srand((int) $seed, MT_RAND_MT19937).
func NewMT19937(seed int64) *MT19937 {
	m := &MT19937{}
	m.Seed(seed)
	return m
}

// NewRandomMT19937 returns a new [MT19937] seeded from crypto/rand, matching
// mt_srand() with no arguments.
func NewRandomMT19937() *MT19937 {
	m := &MT19937{}
	m.SeedRandom()
	return m
}

// Seed initializes the generator state from seed (truncated to 32 bits,
// matching PHP's MT_RAND_MT19937 seeding).
func (m *MT19937) Seed(seed int64) {
	m.state[0] = uint32(seed)
	for i := 1; i < mtN; i++ {
		prev := m.state[i-1]
		m.state[i] = mtInitFactor*(prev^(prev>>30)) + uint32(i)
	}
	m.index = mtN
}

// SeedRandom seeds the generator from crypto/rand.
func (m *MT19937) SeedRandom() {
	var buf [4]byte
	if _, err := rand.Read(buf[:]); err != nil {
		// crypto/rand.Read only fails on broken OS entropy sources; fall back to a fixed non-zero seed rather than panicking.
		m.Seed(5489)
		return
	}
	m.Seed(int64(binary.LittleEndian.Uint32(buf[:])))
}

// NextUint32 returns the next raw 32-bit unsigned Mersenne Twister output.
func (m *MT19937) NextUint32() uint32 {
	if m.index >= mtN {
		m.twist()
	}
	y := m.state[m.index]
	m.index++

	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

// NextInt31 returns the next 31-bit non-negative integer in [0, MTGetRandMax],
// matching PHP's mt_rand() with no arguments.
func (m *MT19937) NextInt31() int64 {
	return int64(m.NextUint32() >> 1)
}

// IntRange returns a uniformly distributed integer in [min, max] inclusive,
// reproducing PHP's unbiased mt_rand($min, $max) range scaling in MT_RAND_MT19937 mode.
// If min > max, the bounds are swapped.
func (m *MT19937) IntRange(min, max int64) int64 {
	if min > max {
		min, max = max, min
	}
	umax := uint64(max) - uint64(min)
	if umax <= math.MaxUint32 {
		r := m.NextUint32()
		if umax == math.MaxUint32 {
			return int64(uint64(min) + uint64(r))
		}
		rangeSize := uint32(umax) + 1
		limit := math.MaxUint32 - (math.MaxUint32-uint32(umax))%rangeSize
		for r > limit {
			r = m.NextUint32()
		}
		return int64(uint64(min) + uint64(r%rangeSize))
	}

	next64 := func() uint64 {
		lo := uint64(m.NextUint32())
		hi := uint64(m.NextUint32())
		return lo | (hi << 32)
	}
	r := next64()
	if umax == math.MaxUint64 {
		return int64(uint64(min) + r)
	}
	rangeSize := umax + 1
	limit := math.MaxUint64 - (math.MaxUint64-umax)%rangeSize
	for r > limit {
		r = next64()
	}
	return int64(uint64(min) + r%rangeSize)
}

// Float64 returns a floating-point value in [0, 1] matching PHP's
// mt_rand() / mt_getrandmax().
func (m *MT19937) Float64() float64 {
	return float64(m.NextInt31()) / float64(MTGetRandMax)
}

// Float64HalfOpen returns a floating-point value in [0, 1) matching PHP's
// mt_rand() / (mt_getrandmax() + 1).
func (m *MT19937) Float64HalfOpen() float64 {
	return float64(m.NextInt31()) / float64(MTGetRandMax+1)
}

func (m *MT19937) twist() {
	for i := 0; i < mtN; i++ {
		y := (m.state[i] & mtUpperMask) | (m.state[(i+1)%mtN] & mtLowerMask)
		m.state[i] = m.state[(i+mtM)%mtN] ^ (y >> 1)
		if y&1 != 0 {
			m.state[i] ^= mtMatrixA
		}
	}
	m.index = 0
}
