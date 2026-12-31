package main

import (
	"encoding/binary"
	"testing"
)

// Windows cuts letters at the line limits in the font, so the dots of a final yeh must lie inside them.
func TestArabicFontLimit(t *testing.T) {
	for i, b := range [][]byte{plexRegular, plexMedium, plexBold} {
		for k := 0; k < int(binary.BigEndian.Uint16(b[4:])); k++ {
			if e := b[12+k*16:]; string(e[:4]) == "OS/2" {
				if down := binary.BigEndian.Uint16(b[int(binary.BigEndian.Uint32(e[8:]))+76:]); down < 470 {
					t.Errorf("font %d: limit %d", i, down)
				}
			}
		}
	}
}
