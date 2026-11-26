package classfileparser

import (
	"errors"
	"testing"
)

func TestDecodeModifiedUtf8(t *testing.T) {
	cases := map[string]struct {
		data []byte
		want string
	}{
		"empty":          {nil, ""},
		"ASCII":          {[]byte("Foo"), "Foo"},
		"two bytes":      {[]byte{0xC3, 0xA9}, "é"},
		"null character": {[]byte{'a', 0xC0, 0x80, 'b'}, "a\x00b"},
		"three bytes":    {[]byte{0xE2, 0x82, 0xAC}, "€"},
		"surrogate pair": {
			[]byte{0xED, 0xA0, 0xBD, 0xED, 0xB8, 0x80},
			"😀",
		},
		"unpaired high":   {[]byte{0xED, 0xA0, 0xBD, 'x'}, "\xED\xA0\xBDx"},
		"unpaired low":    {[]byte{0xED, 0xB8, 0x80}, "\xED\xB8\x80"},
		"high at the end": {[]byte{'x', 0xED, 0xA0, 0xBD}, "x\xED\xA0\xBD"},
		"two high in a row": {
			[]byte{0xED, 0xA0, 0xBD, 0xED, 0xA0, 0xBD},
			"\xED\xA0\xBD\xED\xA0\xBD",
		},
		"pair after unpaired": {
			[]byte{0xED, 0xB8, 0x80, 0xED, 0xA0, 0xBD, 0xED, 0xB8, 0x80},
			"\xED\xB8\x80😀",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := decodeModifiedUtf8(c.data)

			if err != nil || got != c.want {
				t.Fatalf("got %q, %v, want %q", got, err, c.want)
			}
		})
	}
}

func TestDecodeModifiedUtf8Malformed(t *testing.T) {
	cases := map[string]struct {
		data    []byte
		message string
	}{
		"continuation byte first": {
			[]byte{'a', 0x80},
			"malformed class file: invalid modified UTF-8 at byte 1",
		},
		"four-byte sequence": {
			[]byte{0xF0, 0x9F, 0x98, 0x80},
			"malformed class file: invalid modified UTF-8 at byte 0",
		},
		"truncated two bytes": {
			[]byte{0xC3},
			"malformed class file: invalid modified UTF-8 at byte 0",
		},
		"truncated three bytes": {
			[]byte{'a', 'b', 0xE2, 0x82},
			"malformed class file: invalid modified UTF-8 at byte 2",
		},
		"invalid continuation": {
			[]byte{0xE2, 0x28, 0xA1},
			"malformed class file: invalid modified UTF-8 at byte 0",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := decodeModifiedUtf8(c.data)

			if !errors.Is(err, ErrMalformed) || err.Error() != c.message {
				t.Fatalf("got %v, want %s", err, c.message)
			}
		})
	}
}
