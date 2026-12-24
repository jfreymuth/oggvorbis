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
