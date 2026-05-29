package main

import (
	"encoding/binary"
	"fmt"
	"image/png"
	"os"
)

func main() {
	sizes := []int{16, 32, 48, 256}
	var pixelsList [][]byte

	for _, sz := range sizes {
		f, err := os.Open(fmt.Sprintf("E:/CodeSeek/assets/icon-c-%d.png", sz))
		if err != nil {
			panic(err)
		}
		img, _ := png.Decode(f)
		f.Close()

		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		pix := make([]byte, w*h*4)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r, g, b2, a := img.At(x, y).RGBA()
				off := (y*w + x) * 4
				pix[off] = byte(b2 >> 8)
				pix[off+1] = byte(g >> 8)
				pix[off+2] = byte(r >> 8)
				pix[off+3] = byte(a >> 8)
			}
		}
		pixelsList = append(pixelsList, pix)
	}

	out, _ := os.Create("E:/CodeSeek/cmd/codeseek-gui/codeseek.ico")
	defer out.Close()

	binary.Write(out, binary.LittleEndian, uint16(0))
	binary.Write(out, binary.LittleEndian, uint16(1))
	binary.Write(out, binary.LittleEndian, uint16(len(sizes)))

	headerSize := 6
	entrySize := 16
	dataOffset := uint32(headerSize + len(sizes)*entrySize)

	type entry struct{ w, h uint8; size, offset uint32 }
	var entries []entry
	for i, sz := range sizes {
		var w, h uint8
		if sz >= 256 { w, h = 0, 0 } else { w, h = uint8(sz), uint8(sz) }
		entries = append(entries, entry{w, h, uint32(len(pixelsList[i])), dataOffset})
		dataOffset += uint32(len(pixelsList[i]))
	}

	for _, e := range entries {
		binary.Write(out, binary.LittleEndian, e.w)
		binary.Write(out, binary.LittleEndian, e.h)
		binary.Write(out, binary.LittleEndian, uint8(0))
		binary.Write(out, binary.LittleEndian, uint8(0))
		binary.Write(out, binary.LittleEndian, uint16(1))
		binary.Write(out, binary.LittleEndian, uint16(32))
		binary.Write(out, binary.LittleEndian, e.size)
		binary.Write(out, binary.LittleEndian, e.offset)
	}

	for _, pix := range pixelsList {
		out.Write(pix)
	}

	fmt.Println("Multi-res ICO created:", len(sizes), "sizes")
}
