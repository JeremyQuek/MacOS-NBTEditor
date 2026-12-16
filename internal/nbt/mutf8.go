package nbt

import (
	"errors"
	"unicode/utf16"
	"unicode/utf8"
)

// NBT strings use Java's "modified UTF-8": U+0000 is written as C0 80 and
// characters outside the BMP are written as two 3-byte surrogates.

var errBadMUTF8 = errors.New("nbt: invalid modified UTF-8 string")

func decodeMUTF8(b []byte) (string, error) {
	ascii := true
	for _, c := range b {
		if c == 0 || c >= 0x80 {
			ascii = false
			break
		}
	}
	if ascii {
		return string(b), nil
	}

	units := make([]uint16, 0, len(b))
	for i := 0; i < len(b); {
		c := b[i]
		switch {
		case c == 0:
			return "", errBadMUTF8
		case c < 0x80:
			units = append(units, uint16(c))
			i++
		case c&0xE0 == 0xC0:
			if i+1 >= len(b) || b[i+1]&0xC0 != 0x80 {
				return "", errBadMUTF8
			}
			u := uint16(c&0x1F)<<6 | uint16(b[i+1]&0x3F)
			// Only the null character may use an overlong 2-byte form.
			if u < 0x80 && u != 0 {
				return "", errBadMUTF8
			}
			units = append(units, u)
			i += 2
		case c&0xF0 == 0xE0:
			if i+2 >= len(b) || b[i+1]&0xC0 != 0x80 || b[i+2]&0xC0 != 0x80 {
				return "", errBadMUTF8
			}
			u := uint16(c&0x0F)<<12 | uint16(b[i+1]&0x3F)<<6 | uint16(b[i+2]&0x3F)
			if u < 0x800 {
				return "", errBadMUTF8
			}
			units = append(units, u)
			i += 3
		default:
			return "", errBadMUTF8
		}
	}

	// Pair surrogates. A lone surrogate can't be kept in a Go string without
	// changing its bytes on write, so reject it rather than corrupt it.
	runes := make([]rune, 0, len(units))
	for i := 0; i < len(units); i++ {
		u := rune(units[i])
		if utf16.IsSurrogate(u) {
			if i+1 >= len(units) {
				return "", errBadMUTF8
			}
			r := utf16.DecodeRune(u, rune(units[i+1]))
			if r == utf8.RuneError {
				return "", errBadMUTF8
			}
			runes = append(runes, r)
			i++
			continue
		}
		runes = append(runes, u)
	}
	return string(runes), nil
}

func encodeMUTF8(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		switch {
		case r == 0:
			out = append(out, 0xC0, 0x80)
		case r < 0x80:
			out = append(out, byte(r))
		case r < 0x800:
			out = append(out, 0xC0|byte(r>>6), 0x80|byte(r&0x3F))
		case r < 0x10000:
			out = append(out, 0xE0|byte(r>>12), 0x80|byte(r>>6&0x3F), 0x80|byte(r&0x3F))
		default:
			hi, lo := utf16.EncodeRune(r)
			for _, u := range [2]rune{hi, lo} {
				out = append(out, 0xE0|byte(u>>12), 0x80|byte(u>>6&0x3F), 0x80|byte(u&0x3F))
			}
		}
	}
	return out
}
