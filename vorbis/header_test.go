package vorbis

import "testing"

func TestCommentHeaderRejectsCountLargerThanPacket(t *testing.T) {
	// Vendor length 0, then 2^20 comments, but no bytes are left for them.
	header := []byte("\x03vorbis\x00\x00\x00\x00\x00\x00\x10\x00")
	var d Decoder
	if err := d.ReadHeader(header); err == nil {
		t.Fatal("expected an error for a comment count larger than the packet")
	}
}

// identificationHeader returns an identification header. The low 4 bits
// of blocksizes hold the exponent of blocksize_0, the high 4 bits the
// exponent of blocksize_1.
func identificationHeader(channels byte, sampleRate uint32, blocksizes byte) []byte {
	h := []byte("\x01vorbis\x00\x00\x00\x00")
	h = append(h, channels, byte(sampleRate), byte(sampleRate>>8), byte(sampleRate>>16), byte(sampleRate>>24))
	h = append(h, make([]byte, 12)...)
	return append(h, blocksizes, 1)
}

func TestIdentificationHeaderLimits(t *testing.T) {
	for _, c := range []struct {
		name       string
		channels   byte
		sampleRate uint32
		blocksizes byte
		valid      bool
	}{
		{"block sizes 64 and 8192", 2, 44100, 0xD6, true},
		{"block sizes 256 and 256", 1, 8000, 0x88, true},
		{"block size 1", 1, 44100, 0x00, false},
		{"block size 32", 1, 44100, 0x85, false},
		{"block size 16384", 1, 44100, 0xE6, false},
		{"blocksize_0 larger than blocksize_1", 1, 44100, 0x8B, false},
		{"0 channels", 0, 44100, 0xB8, false},
		{"sample rate 0", 1, 0, 0xB8, false},
	} {
		var d Decoder
		err := d.ReadHeader(identificationHeader(c.channels, c.sampleRate, c.blocksizes))
		if valid := err == nil; valid != c.valid {
			t.Errorf("%s: got valid=%v, expected %v (%v)", c.name, valid, c.valid, err)
		}
	}
}
