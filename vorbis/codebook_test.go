package vorbis

import "testing"

func TestCodebookRejectsZeroEntries(t *testing.T) {
	// "BCV", dimensions=1, entries=0 (LSB-first bit packing).
	data := []byte{66, 67, 86, 1, 0, 0, 0, 0}
	var c codebook
	if err := c.ReadFrom(newBitReader(data)); err == nil {
		t.Fatal("expected error for codebook with zero entries")
	}
}

func TestCodebookOneEntry(t *testing.T) {
	// "BCV", dimensions=1, entries=1, unordered, non-sparse,
	// codeword length 1, lookup type 0.
	data := []byte{66, 67, 86, 1, 0, 1, 0, 0, 0, 0}
	var c codebook
	if err := c.ReadFrom(newBitReader(data)); err != nil {
		t.Fatalf("one-entry codebook: %v", err)
	}
}

func TestCodebookRejectsZeroDimensionsWithLookup(t *testing.T) {
	// "BCV", dimensions=0, entries=2, unordered, non-sparse,
	// codeword lengths 1,1, lookup type 1.
	data := []byte{66, 67, 86, 0, 0, 2, 0, 0, 0, 16}
	var c codebook
	if err := c.ReadFrom(newBitReader(data)); err == nil {
		t.Fatal("expected error for lookup codebook with zero dimensions")
	}
}

func TestCodebookRejectsOrderedRunPastEntries(t *testing.T) {
	// "BCV", dimensions=1, entries=2, ordered, codeword length 1,
	// run of 3 entries.
	data := []byte{66, 67, 86, 1, 0, 2, 0, 0, 193}
	var c codebook
	if err := c.ReadFrom(newBitReader(data)); err == nil {
		t.Fatal("expected error for ordered run past the entry count")
	}
}

func TestCodebookRejectsValuesSizeOverflow(t *testing.T) {
	// "BCV", dimensions=65535, entries=65538, ordered run covering all
	// entries, lookup type 1. entries*dimensions overflows uint32.
	data := []byte{66, 67, 86, 255, 255, 2, 0, 1, 129, 0, 192, 0}
	var c codebook
	if err := c.ReadFrom(newBitReader(data)); err == nil {
		t.Fatal("expected error for overflowing values table size")
	}
}
