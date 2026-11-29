package live

import (
	"bytes"
	"errors"
	"io"
)

var (
	soi = []byte{0xFF, 0xD8} // JPEG start of image
	eoi = []byte{0xFF, 0xD9} // JPEG end of image
)

const maxFrameSize = 8 << 20

// ErrFrameTooLarge means the stream contained no JPEG end marker within maxFrameSize.
var ErrFrameTooLarge = errors.New("jpeg frame larger than 8 MB")

// ReadFrames splits a raw MJPEG stream (concatenated JPEG images, as written
// by `ffmpeg -f mjpeg`) and calls onFrame for each complete image. It returns
// when r returns an error; io.EOF is reported as nil.
func ReadFrames(r io.Reader, onFrame func([]byte)) error {
	buf := make([]byte, 0, 256<<10)
	chunk := make([]byte, 64<<10)
	for {
		n, err := r.Read(chunk)
		buf = append(buf, chunk[:n]...)
		buf = emitFrames(buf, onFrame)
		if len(buf) > maxFrameSize {
			return ErrFrameTooLarge
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// emitFrames calls onFrame for every complete JPEG in buf and returns the
// unconsumed remainder.
func emitFrames(buf []byte, onFrame func([]byte)) []byte {
	for {
		start := bytes.Index(buf, soi)
		if start < 0 {
			// Keep a trailing 0xFF in case it begins a marker split across reads.
			if n := len(buf); n > 0 && buf[n-1] == 0xFF {
				return append(buf[:0], 0xFF)
			}
			return buf[:0]
		}
		end := bytes.Index(buf[start+len(soi):], eoi)
		if end < 0 {
			return append(buf[:0], buf[start:]...)
		}
		end += start + len(soi) + len(eoi)
		onFrame(bytes.Clone(buf[start:end]))
		buf = buf[end:]
	}
}
