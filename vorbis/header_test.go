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
