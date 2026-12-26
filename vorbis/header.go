package vorbis

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	headerTypeIdentification = 1
	headerTypeComment        = 3
	headerTypeSetup          = 5
)

func (d *Decoder) readIdentificationHeader(h []byte) error {
	if len(h) <= 22 {
		return errors.New("vorbis: decoding error")
	}
	le := binary.LittleEndian
	version := le.Uint32(h)
	if version != 0 {
		return errors.New("vorbis: decoding error")
	}
	d.channels = int(h[4])
	d.sampleRate = int(le.Uint32(h[5:]))
	d.Bitrate.Maximum = int(le.Uint32(h[9:]))
	d.Bitrate.Nominal = int(le.Uint32(h[13:]))
	d.Bitrate.Minimum = int(le.Uint32(h[17:]))
	d.blocksize[0] = 1 << (h[21] & 0x0F)
	d.blocksize[1] = 1 << (h[21] >> 4)
	if h[22]&1 == 0 {
		return errors.New("vorbis: decoding error")
	}
	// The Vorbis I specification (section 4.2.2) allows block sizes from
	// 64 to 8192 with blocksize_0 <= blocksize_1, and requires at least
	// one channel and a sample rate above 0.
	switch {
	case d.channels == 0:
		return errors.New("vorbis: invalid identification header: 0 channels")
	case d.sampleRate == 0:
		return errors.New("vorbis: invalid identification header: sample rate 0")
	case d.blocksize[0] < 64 || d.blocksize[0] > d.blocksize[1] || d.blocksize[1] > 8192:
		return fmt.Errorf("vorbis: invalid identification header: block sizes %d and %d, expected 64 <= blocksize_0 <= blocksize_1 <= 8192", d.blocksize[0], d.blocksize[1])
	}
	return nil
}

func (d *Decoder) readCommentHeader(h []byte) error {
	var err error
	defer func() {
		if recover() != nil {
			err = errors.New("vorbis: decoding error")
		}
	}()
	le := binary.LittleEndian
	vendorLen := le.Uint32(h)
	h = h[4:]
	d.Vendor = string(h[:vendorLen])
	h = h[vendorLen:]
	numComments := int(le.Uint32(h))
	h = h[4:]
	// Each comment starts with a 4 byte length, so the count cannot be
	// larger than the bytes left divided by 4.
	if numComments < 0 || numComments > len(h)/4 {
		return fmt.Errorf("vorbis: invalid comment header: %d comments, but %d bytes left", uint32(numComments), len(h))
	}
	d.Comments = make([]string, numComments)
	for i := 0; i < numComments; i++ {
		commentLen := le.Uint32(h)
		h = h[4:]
		d.Comments[i] = string(h[:commentLen])
		h = h[commentLen:]
	}
	return err
}
