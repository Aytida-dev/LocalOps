package generator

import (
	"math/bits"
)

// Replay the MT19937 seed and sampling rules of existing labs.
type variantRNG struct {
	state [624]uint32
	pos   int
}

func newVariant(seed int) *variantRNG {
	r := &variantRNG{pos: 624}
	x := r.state[:]
	x[0] = 19650218
	mix := func(v uint32) uint32 { return v ^ (v >> 30) }
	for i := 1; i < len(x); i++ {
		x[i] = 1812433253*mix(x[i-1]) + uint32(i)
	}
	i := 1
	advance := func() {
		i++
		if i == len(x) {
			x[0] = x[i-1]
			i = 1
		}
	}
	for range 624 {
		x[i] = (x[i] ^ (mix(x[i-1]) * 1664525)) + uint32(seed)
		advance()
	}
	for range 623 {
		x[i] = (x[i] ^ (mix(x[i-1]) * 1566083941)) - uint32(i)
		advance()
	}
	x[0] = 1 << 31
	return r
}

func (r *variantRNG) next() uint32 {
	x := r.state[:]
	if r.pos == len(x) {
		for i := range x {
			v := (x[i] & 0x80000000) | (x[(i+1)%624] & 0x7fffffff)
			x[i] = x[(i+397)%624] ^ (v >> 1)
			if v&1 != 0 {
				x[i] ^= 0x9908b0df
			}
		}
		r.pos = 0
	}
	y := x[r.pos]
	r.pos++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	return y ^ (y >> 18)
}

func (r *variantRNG) below(n int) int {
	for {
		k := int(r.next() >> (32 - bits.Len(uint(n))))
		if k < n {
			return k
		}
	}
}

func (r *variantRNG) sample(low, limit, count int) []int {
	size := limit - low
	result := make([]int, 0, count)
	// The supported stages draw at most four items per sample.
	if size <= 21 {
		pool := make([]int, size)
		for i := range pool {
			pool[i] = low + i
		}
		for range count {
			j := r.below(len(pool))
			result = append(result, pool[j])
			pool[j] = pool[len(pool)-1]
			pool = pool[:len(pool)-1]
		}
	} else {
		seen := map[int]bool{}
		for len(result) < count {
			j := low + r.below(size)
			if !seen[j] {
				result = append(result, j)
				seen[j] = true
			}
		}
	}
	return result
}
