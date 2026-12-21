package kernel

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand/v2"
)

// RNG wraps a deterministic math/rand/v2 PCG generator with lossless JSON serialization.
type RNG struct {
	pcg *rand.PCG
	r   *rand.Rand
}

// NewRNG initializes a deterministic PCG generator from two 64-bit seeds.
func NewRNG(seed1, seed2 uint64) *RNG {
	p := rand.NewPCG(seed1, seed2)
	return &RNG{
		pcg: p,
		r:   rand.New(p), // #nosec G404 -- deterministic simulation PRNG
	}
}

// NewRNGFromSeed derives both PCG streams deterministically from a single 64-bit world seed.
func NewRNGFromSeed(seed uint64) *RNG {
	return SplitRNG(seed, "world:main", 0, 0)
}

// SplitRNG creates an isolated deterministic substream keyed by (worldSeed, domainTag, entityID, tick)
// so lazy generation in one domain never perturbs unrelated macro RNG streams.
func SplitRNG(worldSeed uint64, domainTag string, entityID EntityID, tick Tick) *RNG {
	r := NewRNG(1, 1)
	SplitRNGInto(r, worldSeed, domainTag, entityID, tick)
	return r
}

// SplitRNGInto reseeds dst in-place with an isolated deterministic substream keyed by
// (worldSeed, domainTag, entityID, tick), avoiding heap allocations in hot simulation loops.
func SplitRNGInto(dst *RNG, worldSeed uint64, domainTag string, entityID EntityID, tick Tick) {
	if dst == nil {
		return
	}
	var stackBuf [64]byte
	var buf []byte
	totalLen := 24 + len(domainTag)
	if totalLen <= len(stackBuf) {
		buf = stackBuf[:totalLen]
	} else {
		buf = make([]byte, totalLen)
	}
	binary.LittleEndian.PutUint64(buf[0:8], worldSeed)
	binary.LittleEndian.PutUint64(buf[8:16], uint64(entityID))
	binary.LittleEndian.PutUint64(buf[16:24], uint64(tick)) // #nosec G115 -- two's complement bit pattern for SHA-256 seed derivation
	copy(buf[24:], domainTag)
	sum := sha256.Sum256(buf)
	s1 := binary.LittleEndian.Uint64(sum[0:8])
	s2 := binary.LittleEndian.Uint64(sum[8:16])
	dst.ensureInit()
	dst.pcg.Seed(s1, s2)
}

func (g *RNG) ensureInit() {
	if g.pcg == nil || g.r == nil {
		g.pcg = rand.NewPCG(1, 1)
		g.r = rand.New(g.pcg) // #nosec G404 -- deterministic simulation PRNG
	}
}

// Uint64 returns a pseudo-random uint64.
func (g *RNG) Uint64() uint64 {
	g.ensureInit()
	return g.r.Uint64()
}

// IntN returns a pseudo-random int in [0, n).
func (g *RNG) IntN(n int) int {
	g.ensureInit()
	return g.r.IntN(n)
}

// Float64 returns a pseudo-random float64 in [0.0, 1.0).
func (g *RNG) Float64() float64 {
	g.ensureInit()
	return g.r.Float64()
}

// NormFloat64 returns a normally distributed float64 (mean 0, stddev 1).
func (g *RNG) NormFloat64() float64 {
	g.ensureInit()
	return g.r.NormFloat64()
}

// MarshalBinary returns the exact binary state of the underlying PCG stream.
func (g *RNG) MarshalBinary() ([]byte, error) {
	g.ensureInit()
	b, err := g.pcg.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("marshal rng binary: %w", err)
	}
	return b, nil
}

// UnmarshalBinary restores the exact binary state and reconstructs the rand.Rand wrapper.
func (g *RNG) UnmarshalBinary(data []byte) error {
	p := new(rand.PCG)
	if err := p.UnmarshalBinary(data); err != nil {
		return fmt.Errorf("unmarshal rng binary: %w", err)
	}
	g.pcg = p
	g.r = rand.New(p) // #nosec G404 -- deterministic simulation PRNG
	return nil
}

// MarshalJSON encodes the binary PCG state as a base64 JSON string (avoiding encoding/json "{}" loss).
func (g *RNG) MarshalJSON() ([]byte, error) {
	b, err := g.MarshalBinary()
	if err != nil {
		return nil, err
	}
	return json.Marshal(base64.StdEncoding.EncodeToString(b))
}

// UnmarshalJSON decodes the base64 binary PCG state and reconstructs the generator.
func (g *RNG) UnmarshalJSON(data []byte) error {
	var encoded string
	if err := json.Unmarshal(data, &encoded); err != nil {
		return fmt.Errorf("unmarshal rng json string: %w", err)
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return fmt.Errorf("decode rng base64: %w", err)
	}
	return g.UnmarshalBinary(raw)
}
