package classfileparser

import (
	"fmt"
	"unicode/utf16"
	"unicode/utf8"
)

// decodeModifiedUtf8 converts the modified UTF-8 of a CONSTANT_Utf8 entry into
// a Go string. Surrogate pairs become a single UTF-8 character; an unpaired
// surrogate, legal in a Java string but not in UTF-8, keeps its 3-byte
// encoding so that no information is lost.
func decodeModifiedUtf8(b []byte) (string, error) {
	if isASCII(b) {
		return string(b), nil
	}

	units := make([]uint16, 0, len(b))
	for i := 0; i < len(b); {
		unit, size := decodeUtf16Unit(b[i:])
		if size == 0 {
			return "", fmt.Errorf(
				"%w: invalid modified UTF-8 at byte %d",
				ErrMalformed,
				i,
			)
		}

		units = append(units, unit)
		i += size
	}

	return encodeUtf16Units(units), nil
}

func isASCII(b []byte) bool {
	for _, c := range b {
		if c >= utf8.RuneSelf {
			return false
		}
	}

	return true
}

func decodeUtf16Unit(b []byte) (uint16, int) {
	switch {
	case b[0] < 0x80:
		return uint16(b[0]), 1
	case b[0]&0xE0 == 0xC0 && len(b) >= 2 && isContinuation(b[1]):
		return uint16(b[0]&0x1F)<<6 | uint16(b[1]&0x3F), 2
	case b[0]&0xF0 == 0xE0 && len(b) >= 3 &&
		isContinuation(b[1]) && isContinuation(b[2]):
		return uint16(b[0]&0x0F)<<12 |
			uint16(b[1]&0x3F)<<6 |
			uint16(b[2]&0x3F), 3
	default:
		return 0, 0
	}
}

func isContinuation(c byte) bool {
	return c&0xC0 == 0x80
}

func encodeUtf16Units(units []uint16) string {
	var s []byte
	for i := 0; i < len(units); i++ {
		r := rune(units[i])
		if i+1 < len(units) {
			pair := utf16.DecodeRune(r, rune(units[i+1]))
			if pair != utf8.RuneError {
				s = utf8.AppendRune(s, pair)
				i++
				continue
			}
		}

		if utf16.IsSurrogate(r) {
			s = append(
				s,
				0xE0|byte(r>>12),
				0x80|byte(r>>6)&0x3F,
				0x80|byte(r)&0x3F,
			)
			continue
		}

		s = utf8.AppendRune(s, r)
	}

	return string(s)
}
