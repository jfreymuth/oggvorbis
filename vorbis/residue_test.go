package vorbis

import "testing"

// vqCodebook writes a codebook with 2 entries of length 1 and lookup
// type 2.
func (w *bitWriter) vqCodebook(dimensions uint32) {
	w.write(codebookPattern, 24)
	w.write(dimensions, 16)
	w.write(2, 24)
	w.write(0, 1)  // ordered
	w.write(0, 1)  // sparse
	w.write(0, 5)  // length 1
	w.write(0, 5)  // length 1
	w.write(2, 4)  // lookup type
	w.write(0, 32) // minimum value
	w.write(0, 32) // delta value
	w.write(0, 4)  // value bits 1
	w.write(0, 1)  // sequence
	w.write(0, uint(2*dimensions))
}

// setupHeader returns a setup header for one channel with two codebooks,
// one floor of type 1 and one residue of type 1. The residue uses the
// given classbook and codebook 1 in its first pass.
func setupHeader(classbook uint32, books ...func(w *bitWriter)) []byte {
	w := &bitWriter{data: []byte("\x05vorbis"), bits: 56}
	w.write(uint32(len(books)-1), 8)
	for _, book := range books {
		book(w)
	}
	w.write(0, 6)  // 1 time domain transform
	w.write(0, 16) // of type 0
	w.write(0, 6)  // 1 floor
	w.write(1, 16) // of type 1
	w.write(0, 5)  // no partitions
	w.write(0, 3)  // class 0: dimension 1
	w.write(0, 2)  // no subclasses
	w.write(0, 8)  // no subclass book
	w.write(0, 2)  // multiplier 1
	w.write(0, 4)  // range bits
	w.write(0, 6)  // 1 residue
	w.write(1, 16) // of type 1
	w.write(0, 24) // begin
	w.write(64, 24)
	w.write(31, 24) // partition size 32
	w.write(0, 6)   // 1 classification
	w.write(classbook, 8)
	w.write(1, 3) // cascade: first pass only
	w.write(0, 1)
	w.write(1, 8)  // codebook 1 in the first pass
	w.write(0, 6)  // 1 mapping
	w.write(0, 16) // of type 0
	w.write(0, 1)  // 1 submap
	w.write(0, 1)  // no coupling
	w.write(0, 2)  // reserved
	w.write(0, 8)  // unused
	w.write(0, 8)  // floor 0
	w.write(0, 8)  // residue 0
	w.write(0, 6)  // 1 mode
	w.write(0, 1)  // short blocks
	w.write(0, 16) // window type
	w.write(0, 16) // transform type
	w.write(0, 8)  // mapping 0
	w.write(1, 1)  // framing
	return w.data
}

func TestResidueRejectsBooksThatCannotAdvance(t *testing.T) {
	scalarBook := func(dimensions uint32) func(*bitWriter) {
		return func(w *bitWriter) { w.codebook(dimensions, 1, 1) }
	}
	vqBook := func(dimensions uint32) func(*bitWriter) {
		return func(w *bitWriter) { w.vqCodebook(dimensions) }
	}
	for _, c := range []struct {
		name      string
		classbook uint32
		books     []func(*bitWriter)
		valid     bool
	}{
		{"valid books", 0, []func(*bitWriter){scalarBook(1), vqBook(1)}, true},
		{"classbook with 0 dimensions", 0, []func(*bitWriter){scalarBook(0), vqBook(1)}, false},
		{"codebook with 0 dimensions", 0, []func(*bitWriter){scalarBook(1), vqBook(0)}, false},
		{"codebook without value mapping", 0, []func(*bitWriter){scalarBook(1), scalarBook(1)}, false},
		{"classbook out of range", 2, []func(*bitWriter){scalarBook(1), vqBook(1)}, false},
		{"codebook out of range", 0, []func(*bitWriter){scalarBook(1)}, false},
	} {
		var d Decoder
		if err := d.ReadHeader([]byte("\x01vorbis\x00\x00\x00\x00\x01\x44\xac\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x88\x01")); err != nil {
			t.Fatal(err)
		}
		err := d.ReadHeader(setupHeader(c.classbook, c.books...))
		if valid := err == nil; valid != c.valid {
			t.Errorf("%s: got valid=%v, expected %v (%v)", c.name, valid, c.valid, err)
			continue
		}
		if c.valid {
			endsWithin(t, func() { d.Decode([]byte{0x02, 0, 0, 0xFF, 0xFF}) })
		}
	}
}
