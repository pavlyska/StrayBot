package art

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"math/rand/v2"
)

// Negative seeds store mixed-radix genes. Existing positive seeds keep their old sprites.
func Encode(d DNA) int64 {
	n := d.Name
	for _, p := range [][2]int{{4, d.Mood}, {6, d.Rank}, {3, d.Tail}, {3, d.Ear}, {6, d.Eyes}, {5, d.Pattern}, {10, d.Coat}} {
		n = n*p[0] + p[1]
	}
	return -1 - int64(n)
}
func Child(x, y int64) int64 {
	a, b := Genes(x), Genes(y)
	d := Genes(rand.Int64())
	d.Coat = a.Coat
	d.Eyes = b.Eyes
	d.Ear = a.Ear
	d.Tail = b.Tail
	if rand.IntN(2) == 0 {
		d.Pattern = a.Pattern
	} else {
		d.Pattern = b.Pattern
	}
	if rand.IntN(20) == 0 {
		d.Rank = max(3, d.Rank)
		d.Coat = 8
	}
	return Encode(d)
}

type Sprite struct {
	Seed int64
	Hat  int
}

func Scene(room, scene int, cats []Sprite) []byte {
	im := image.NewRGBA(image.Rect(0, 0, 168, 92))
	rect := func(x, y, w, h, c int) {
		draw.Draw(im, image.Rect(x, y, x+w, y+h), image.NewUniform(rgb(c)), image.Point{}, draw.Src)
	}
	wall := []int{0xffd9af, 0x8dd6cb, 0x666594, 0xe39c98, 0xb6b8eb, 0x91bd91, 0x6276a6, 0xc399bf, 0x686298}[scene%9]
	if room&16 != 0 {
		wall = 0x75bcbf
	}
	if room&32 != 0 {
		wall = 0x676795
	}
	rect(0, 0, 168, 92, wall)
	for x := 1; x < 168; x += 9 {
		rect(x, 0, 1, 64, shade(wall, .94))
	}
	rect(0, 60, 168, 32, 0xc38567)
	for y := 60; y < 92; y += 8 {
		rect(0, y, 168, 1, 0x955970)
	}
	rect(0, 58, 168, 3, 0xffe7c2)
	rect(52, 6, 64, 39, 0x593955)
	rect(54, 8, 60, 35, shade(wall, .72))
	for x := 56; x < 114; x += 8 {
		rect(x, 30-x%11, 7, 13+x%11, shade(wall, .55))
		rect(x+2, 33-x%11, 2, 2, 0xffda80)
	}
	rect(98, 12, 8, 8, 0xffefb4)
	rect(83, 7, 2, 37, 0xffe7c2)
	rect(50, 44, 68, 3, 0xffe7c2)
	if room&64 != 0 {
		rect(30, 40, 104, 30, 0x773c56)
		rect(33, 42, 98, 15, 0xc5566a)
		rect(31, 58, 102, 7, 0xef8381)
	}
	if room&128 != 0 {
		rect(7, 25, 32, 23, 0x36334b)
		rect(9, 27, 28, 18, 0x6fd8ed)
		rect(17, 34, 8, 4, 0xff894a)
		rect(25, 33, 3, 6, 0xffae56)
		rect(10, 48, 26, 13, 0x815260)
	}
	if room&256 != 0 {
		rect(144, 25, 2, 32, 0x387152)
		for j := 0; j < 4; j++ {
			rect(136+j%2*9, 26+j*5, 10, 5, 0x58a463)
		}
		rect(137, 49, 17, 14, 0xb95649)
	}
	if room&512 != 0 {
		for j := 0; j < 9; j++ {
			rect(24-2*j, 8+4*j, 4*j+2, 5, 0x347963)
			rect(24-j, 9+4*j, 2, 2, 0xffcf53)
		}
	}
	if scene > 0 {
		landscape(rect, scene)
	}
	for i, s := range cats {
		x := 52 + (2*i-len(cats)+1)*24
		rect(x+11, 78, 43, 3, 0x714962)
		rect(x+16, 81, 32, 1, 0x714962)
		draw.Draw(im, image.Rect(x, 25, x+64, 89), render(s.Seed, s.Hat, true), image.Point{}, draw.Over)
	}
	var b bytes.Buffer
	_ = png.Encode(&b, Scale(im, 5))
	return b.Bytes()
}
