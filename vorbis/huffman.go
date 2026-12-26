package vorbis

import "errors"

type huffmanCode struct {
	tree  []uint32
	table [256]uint32 // (value<<4)|length, 0 = fallback to tree
}

// Lookup reads one codeword and returns its entry number. It returns false
// if the codeword leads to a branch that has no entry.
func (h *huffmanCode) Lookup(r *bitReader) (uint32, bool) {
	if r.bitsLeft < 8 {
		r.refill()
	}
	if r.bitsLeft >= 8 {
		entry := h.table[uint8(r.buf)]
		if entry != 0 {
			r.buf >>= entry & 0xf
			r.bitsLeft -= uint(entry & 0xf)
			return entry >> 4, true
		}
	}
	// fallback: tree walk for codes longer than 8 bits
	i := uint32(0)
	for i&1 == 0 {
		i = h.tree[i+r.Read1()]
		if i == 0 {
			return 0, false
		}
	}
	return i >> 1, true
}

type huffmanBuilder struct {
	tree      []uint32
	minLength []uint8
	used      int    // number of entries put into the tree
	space     uint64 // sum of 2^(32-length) over the entries put, 1<<32 for a complete tree
	failed    bool   // an entry did not fit into the tree
}

func newHuffmanBuilder(size uint32) *huffmanBuilder {
	return &huffmanBuilder{
		tree:      make([]uint32, size),
		minLength: make([]uint8, size/2),
	}
}

func (t *huffmanBuilder) Put(entry uint32, length uint8) {
	t.used++
	t.space += 1 << (32 - length)
	if !t.put(0, entry, length-1) {
		t.failed = true
	}
}

func (t *huffmanBuilder) put(index, entry uint32, length uint8) bool {
	if int(index) >= len(t.tree) || length < t.minLength[index/2] {
		return false
	}
	if length == 0 {
		if t.tree[index] == 0 {
			t.tree[index] = entry*2 + 1
			return true
		}
		if t.tree[index+1] == 0 {
			t.tree[index+1] = entry*2 + 1
			t.minLength[index/2] = 1
			return true
		}
		t.minLength[index/2] = 1
		return false
	}
	if t.tree[index]&1 == 0 {
		if t.tree[index] == 0 {
			t.tree[index] = t.findEmpty(index + 2)
		}
		if t.put(t.tree[index], entry, length-1) {
			return true
		}
	}
	if t.tree[index+1]&1 == 0 {
		if t.tree[index+1] == 0 {
			t.tree[index+1] = t.findEmpty(index + 2)
		}
		if t.put(t.tree[index+1], entry, length-1) {
			return true
		}
	}
	t.minLength[index/2] = length + 1
	return false
}

func (t *huffmanBuilder) findEmpty(index uint32) uint32 {
	for int(index) < len(t.tree) && t.tree[index] != 0 {
		index += 2
	}
	return index
}

// build returns an error if the codeword lengths do not describe a complete
// tree (Vorbis I specification, section 3.2.1). There are two exceptions.
// Errata 20150226 allows a codebook with one used entry of length 1, which
// reads one bit of any value. A codebook without used entries is accepted
// because libvorbis accepts it.
func (t *huffmanBuilder) build() (*huffmanCode, error) {
	switch {
	case t.used == 1 && !t.failed && t.space == 1<<31:
		t.tree[1] = t.tree[0]
	case t.failed || t.used > 0 && t.space != 1<<32:
		return nil, errors.New("vorbis: invalid codebook: codeword lengths do not form a complete Huffman tree")
	}
	h := &huffmanCode{tree: t.tree}
	for bits := 0; bits < 256; bits++ {
		i := uint32(0)
		b := uint32(bits)
		for consumed := uint32(1); consumed <= 8; consumed++ {
			next := h.tree[i+b&1]
			b >>= 1
			if next&1 != 0 {
				// leaf: pack (value<<4)|length, guaranteed non-zero since consumed>=1
				h.table[bits] = (next>>1)<<4 | consumed
				break
			}
			if next == 0 {
				break // incomplete tree branch
			}
			i = next
		}
	}
	return h, nil
}
