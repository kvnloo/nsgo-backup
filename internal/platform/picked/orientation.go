package picked

import (
	"encoding/binary"
	"io"

	"github.com/nsgo-dev/nsgo/internal/imageframes"
)

// JPEGOrientation reads a JPEG's EXIF orientation, 1 when absent. Skip other
// segments without reading a whole local file just to probe it.
func JPEGOrientation(src io.ReaderAt) int {
	var header [4]byte
	if _, err := src.ReadAt(header[:2], 0); err != nil || header[0] != 0xff || header[1] != 0xd8 {
		return 1
	}
	for offset := int64(2); ; {
		if _, err := src.ReadAt(header[:], offset); err != nil || header[0] != 0xff || header[1] == 0xda {
			return 1
		}
		n := int(binary.BigEndian.Uint16(header[2:]))
		if n < 2 {
			return 1
		}
		if header[1] == 0xe1 && n > 16 {
			seg := make([]byte, n-2)
			if _, err := src.ReadAt(seg, offset+4); err != nil {
				return 1
			}
			if string(seg[:6]) == "Exif\x00\x00" {
				return imageframes.EXIFOrientation(seg[6:])
			}
		}
		offset += 2 + int64(n)
	}
}
