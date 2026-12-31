package main

import (
	_ "embed"
	"encoding/binary"
	"sort"
)

// The app's Arabic font is IBM Plex Sans Arabic with a lower line limit and so another name
// (tools/arabic-font.py). It draws Arabic, Urdu and Persian; every other language keeps the Windows font.
//
//go:embed arabic/WeshYaniArabic-Regular.ttf
var plexRegular []byte

//go:embed arabic/WeshYaniArabic-Medium.ttf
var plexMedium []byte

//go:embed arabic/WeshYaniArabic-Bold.ttf
var plexBold []byte

var plexRanges = letterRanges(plexRegular)

// letterRanges reads which letters a font has: pairs of first and last, in order.
func letterRanges(b []byte) (out [][2]rune) {
	defer func() {
		if recover() != nil { // not a font: no letters, so the Windows font draws everything
			out = nil
		}
	}()
	u16 := func(at int) int { return int(binary.BigEndian.Uint16(b[at:])) }
	u32 := func(at int) int { return int(binary.BigEndian.Uint32(b[at:])) }
	for i := 0; i < u16(4); i++ {
		if string(b[12+i*16:16+i*16]) != "cmap" {
			continue
		}
		cmap := u32(12 + i*16 + 8)
		for j := 0; j < u16(cmap+2); j++ {
			t := cmap + u32(cmap+4+j*8+4)
			if u16(t) != 4 {
				continue
			}
			n := u16(t+6) / 2
			for k := 0; k < n; k++ {
				last, first := u16(t+14+k*2), u16(t+16+n*2+k*2)
				if first != 0xFFFF {
					out = append(out, [2]rune{rune(first), rune(last)})
				}
			}
			return out
		}
	}
	return nil
}

// plexHas reports whether the font has every letter of s. Direction marks and line ends draw nothing.
func plexHas(s string) bool {
	for _, c := range s {
		if c < ' ' || c >= 0x200B && c <= 0x200F || c >= 0x202A && c <= 0x202E || c >= 0x2066 && c <= 0x2069 {
			continue
		}
		i := sort.Search(len(plexRanges), func(i int) bool { return plexRanges[i][1] >= c })
		if i == len(plexRanges) || plexRanges[i][0] > c {
			return false
		}
	}
	return true
}

func hasArabic(s string) bool {
	for _, c := range s {
		if c >= 0x620 && c <= 0x6FF || c >= 0x750 && c <= 0x77F || c >= 0xFB50 && c <= 0xFDFF || c >= 0xFE70 && c <= 0xFEFC {
			return true
		}
	}
	return false
}
