package oggvorbis

import (
	"bytes"
	"encoding/binary"
	"os"
	"runtime/debug"
	"testing"
)

// oggPage returns an Ogg page with the given header flags, granule
// position and packets. Each packet must be shorter than 255*255 bytes.
func oggPage(flags byte, granule int64, packets ...[]byte) []byte {
	page := []byte("OggS\x00")
	page = append(page, flags)
	page = append(page, make([]byte, 21)...)
	binary.LittleEndian.PutUint64(page[6:], uint64(granule))
	var content []byte
	for _, p := range packets {
		n := len(p)
		for ; n >= 255; n -= 255 {
			page = append(page, 255)
		}
		page = append(page, byte(n))
		content = append(content, p...)
	}
	page[26] = byte(len(page) - 27)
	page = append(page, content...)
	binary.LittleEndian.PutUint32(page[22:], crcUpdate(0, page))
	return page
}

func TestNextPacketReadsManyPagesWithoutPackets(t *testing.T) {
	// Each page has no segments, so it ends no packet. The reader must
	// not use stack space for each page.
	defer debug.SetMaxStack(debug.SetMaxStack(1 << 18))
	var data []byte
	for i := 0; i < 20000; i++ {
		data = append(data, oggPage(0, 0)...)
	}
	r := oggReader{source: bytes.NewReader(data)}
	if _, err := r.NextPacket(); err == nil {
		t.Fatal("expected an error at the end of the stream")
	}
}

func TestReaderReadsManyPacketsWithoutSamples(t *testing.T) {
	// The headers of test.ogg, then pages that each end the stream at
	// granule position 0 with one audio packet. Each packet gives 0
	// samples after the end trim. The reader must not use stack space for
	// each packet.
	f, err := os.Open("testdata/test.ogg")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	in := oggReader{source: f}
	var headers [3][]byte
	for i := range headers {
		if headers[i], err = in.NextPacket(); err != nil {
			t.Fatal(err)
		}
	}
	data := oggPage(headerFlagBeginningOfStream, 0, headers[0])
	data = append(data, oggPage(0, 0, headers[1], headers[2])...)
	for i := 0; i < 20000; i++ {
		data = append(data, oggPage(headerFlagEndOfStream, 0, []byte{0})...)
	}
	defer debug.SetMaxStack(debug.SetMaxStack(1 << 18))
	NewReader(bytes.NewReader(data))
}
