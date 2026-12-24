package vorbis

import (
	"testing"
	"time"
)

// endsWithin fails the test if f does not return within a short time.
func endsWithin(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		f()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("decode did not end")
	}
}

func TestLookupInCodebookWithoutUsedEntriesEnds(t *testing.T) {
	// "BCV", dimensions=1, entries=2, unordered, sparse, both entries
	// unused, lookup type 0. The Huffman tree has no leaf.
	data := []byte{0x42, 0x43, 0x56, 1, 0, 2, 0, 0, 0x02}
	var c codebook
	if err := c.ReadFrom(newBitReader(data)); err != nil {
		t.Fatal(err)
	}
	endsWithin(t, func() { c.DecodeScalar(newBitReader([]byte{0xFF, 0xFF})) })
}

// bitWriter packs values LSB first, in the order that bitReader reads them.
type bitWriter struct {
	data []byte
	bits uint
}

func (w *bitWriter) write(value uint32, n uint) {
	for i := uint(0); i < n; i++ {
		if w.bits%8 == 0 {
			w.data = append(w.data, 0)
		}
		w.data[len(w.data)-1] |= byte(value>>i&1) << (w.bits % 8)
		w.bits++
	}
}

// codebook writes a sparse codebook with lookup type 0. A length of 0
// marks an unused entry.
func (w *bitWriter) codebook(dimensions uint32, lengths ...uint8) {
	w.write(codebookPattern, 24)
	w.write(dimensions, 16)
	w.write(uint32(len(lengths)), 24)
	w.write(0, 1) // ordered
	w.write(1, 1) // sparse
	for _, length := range lengths {
		if length == 0 {
			w.write(0, 1)
			continue
		}
		w.write(1, 1)
		w.write(uint32(length-1), 5)
	}
	w.write(0, 4) // lookup type
}

func TestCodebookHuffmanTreeShape(t *testing.T) {
	for _, c := range []struct {
		name    string
		lengths []uint8
		valid   bool
	}{
		{"complete tree", []uint8{1, 2, 2}, true},
		{"no used entry", []uint8{0, 0}, true},
		{"single entry of length 1", []uint8{1, 0}, true},
		{"underspecified tree", []uint8{1, 2}, false},
		{"overspecified tree", []uint8{1, 1, 1}, false},
		{"single entry of length 2", []uint8{0, 2}, false},
		{"codeword longer than the tree", []uint8{32, 0}, false},
	} {
		w := new(bitWriter)
		w.codebook(1, c.lengths...)
		var book codebook
		err := book.ReadFrom(newBitReader(w.data))
		if valid := err == nil; valid != c.valid {
			t.Errorf("%s: got valid=%v, expected %v (%v)", c.name, valid, c.valid, err)
		}
	}
}

func TestLookupInSingleEntryCodebookReadsOneBit(t *testing.T) {
	// Vorbis I errata 20150226: a single entry codebook returns its entry
	// for a 0 bit and for a 1 bit, and reads one bit.
	w := new(bitWriter)
	w.codebook(1, 0, 1)
	var c codebook
	if err := c.ReadFrom(newBitReader(w.data)); err != nil {
		t.Fatal(err)
	}
	r := newBitReader([]byte{0xFF})
	for i := 0; i < 8; i++ {
		if entry, ok := c.DecodeScalar(r); !ok || entry != 1 {
			t.Fatalf("read %d: got entry %d, ok=%v, expected entry 1", i, entry, ok)
		}
	}
	if r.EOF() {
		t.Fatal("8 reads used more than 8 bits")
	}
}
