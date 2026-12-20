package art

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math/rand/v2"
)

type DNA struct{ Coat, Pattern, Eyes, Ear, Tail, Rank, Mood, Name int }

func Genes(seed int64) DNA {
	if seed < 0 {
		v := -seed - 1
		get := func(n int64) int { x := v % n; v /= n; return int(x) }
		return DNA{get(10), get(5), get(6), get(3), get(3), get(6), get(4), get(16)}
	}
	r := rand.New(rand.NewPCG(uint64(seed), 73))
	roll := r.IntN(1000)
	rank := 0
	for _, n := range []int{550, 800, 940, 990, 999} {
		if roll >= n {
			rank++
		}
	}
	return DNA{r.IntN(10), r.IntN(5), r.IntN(6), r.IntN(3), r.IntN(3), rank, r.IntN(4), r.IntN(16)}
}
func rgb(c int) color.RGBA { return color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255} }
func shade(c int, f float64) int {
	a := rgb(c)
	return int(float64(a.R)*f)<<16 | int(float64(a.G)*f)<<8 | int(float64(a.B)*f)
}
func Cat(seed int64, hat int) *image.RGBA {
	return render(seed, hat, false)
}
func render(seed int64, hat int, cut bool) *image.RGBA {
	d := Genes(seed)
	im := image.NewRGBA(image.Rect(0, 0, 64, 64))
	box := func(x, y, w, h, c int) {
		draw.Draw(im, image.Rect(x, y, x+w, y+h), image.NewUniform(rgb(c)), image.Point{}, draw.Src)
	}
	oval := func(x, y, w, h, c int) {
		for j := -h; j <= h; j++ {
			for i := -w; i <= w; i++ {
				if i*i*h*h+j*j*w*w <= w*w*h*h {
					im.SetRGBA(x+i, y+j, rgb(c))
				}
			}
		}
	}
	sky := []int{0x91cfbd, 0x8bc9ec, 0x939ade, 0xb379ce, 0xed9159, 0x41528c}[d.Rank]
	for y := 0; y < 64; y++ {
		box(0, y, 64, 1, shade(sky, 0.78+float64(y/5)*0.024))
	}
	ink := 0x282039
	cream := 0xfff1d6
	star := func(x, y, c int) { box(x-1, y, 3, 1, c); box(x, y-2, 1, 5, c) }
	oval(49, 13, 8, 8, 0xffe6aa)
	for _, p := range [][2]int{{6, 14}, {9, 31}, {54, 24}, {38, 6}, {58, 35}, {17, 7}} {
		star(p[0], p[1], cream)
	}
	for x := 0; x < 64; x += 8 {
		box(x, 42-x%7, 8, 14, shade(sky, .71))
		box(x+2, 44-x%7, 2, 2, cream)
	}
	box(0, 51, 64, 13, shade(sky, .62))
	box(0, 51, 64, 1, cream)
	oval(33, 55, 24, 3, shade(sky, .43))
	if cut {
		im = image.NewRGBA(im.Bounds())
	}
	fur := []int{0xf6a653, 0xe9ddd5, 0xa7acbc, 0x645471, 0xffcc88, 0xb87e64, 0xefadb5, 0x8db7ce, 0xd1a6e2, 0xf8efd3}[d.Coat]
	dark := shade(fur, .70)
	// Build a single silhouette before outlining the overlapping fur layers.
	mask := image.NewRGBA(im.Bounds())
	bg := im
	im = mask
	for i := 0; i < 18; i++ {
		x, y := 43+min(i, 12), 49-max(0, i-8)
		switch d.Tail {
		case 1:
			x -= max(0, i-12)
			y -= i / 4
		case 2:
			x = 42 + i/2
			y = 48 - i
		}
		c := fur
		if i > 13 {
			c = cream
		} else if i%7 < 3 {
			c = dark
		}
		oval(x, y, 3, 3, c)
	}
	oval(31, 43, 15, 11, dark)
	oval(30, 42, 14, 10, fur)
	oval(30, 46, 8, 7, cream)
	for _, x := range []int{21, 38} {
		oval(x, 51, 5, 3, fur)
		oval(x, 52, 4, 2, cream)
		box(x, 52, 1, 2, dark)
	}
	for _, side := range []int{-1, 1} {
		for j := 0; j < 14; j++ {
			h := 13
			if d.Ear == 1 {
				h = 16
			}
			if d.Ear == 2 {
				h = 11
			}
			x := 30 + side*(14-j/3)
			w := 2 + j/2
			box(x-w, h+j, w*2+1, 1, fur)
			if j >= 4 {
				box(x-w+2, h+j, w*2-3, 1, 0xe77f8b)
			}
		}
	}
	oval(30, 31, 19, 12, fur)
	box(13, 23, 35, 13, fur)
	oval(30, 27, 17, 9, fur)
	switch d.Pattern {
	case 0:
		for _, x := range []int{24, 29, 34} {
			box(x, 19, 3, 5, dark)
			box(x+1, 24, 1, 2, dark)
		}
	case 1:
		oval(20, 27, 7, 6, dark)
		oval(39, 23, 5, 4, 0xd58148)
	case 2:
		oval(30, 35, 8, 7, cream)
		box(28, 21, 5, 14, cream)
	case 3:
		oval(30, 30, 15, 9, dark)
	case 4:
		for _, x := range []int{13, 44} {
			box(x, 31, 4, 2, dark)
			box(x+1, 35, 3, 2, dark)
		}
	}
	im = bg
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			if mask.RGBAAt(x, y).A > 0 {
				box(x-1, y-1, 3, 3, ink)
			}
		}
	}
	draw.Draw(im, im.Bounds(), mask, image.Point{}, draw.Over)
	eye := []int{0x71d6ae, 0x85d3fa, 0xfaca59, 0xa790ff, 0xdaf288, 0xff969c}
	for i, x := range []int{21, 39} {
		box(x-3, 27, 7, 7, ink)
		box(x-2, 26, 5, 9, ink)
		idx := d.Eyes
		if d.Rank >= 2 {
			idx += i + 1
		}
		box(x-2, 30, 5, 3, eye[idx%6])
		box(x, 29, 1, 4, ink)
		box(x-2, 27, 2, 2, 0xffffff)
		if d.Mood == 1 {
			box(x-3, 26, 7, 2, fur)
			box(x-3, 28, 7, 1, ink)
		}
		box(x-3, 35, 5, 2, 0xf38f93)
	}
	oval(27, 36, 4, 3, cream)
	oval(33, 36, 4, 3, cream)
	box(28, 33, 5, 2, ink)
	box(29, 33, 3, 1, 0xff9294)
	box(30, 35, 1, 2, ink)
	box(27, 37, 3, 1, ink)
	box(31, 37, 3, 1, ink)
	if d.Mood == 2 {
		box(29, 38, 3, 2, 0xef8490)
	}
	for _, x := range []int{8, 46} {
		box(x, 34, 7, 1, ink)
		box(x, 37, 6, 1, ink)
	}
	if d.Rank >= 3 {
		star(8, 23, 0xffec86)
		star(52, 30, 0xffec86)
	}
	if hat == 1 {
		box(19, 42, 23, 3, 0xbf3950)
		box(35, 44, 5, 6, 0xe9545c)
		box(23, 42, 6, 1, 0xff9780)
	}
	if hat == 2 {
		box(22, 13, 17, 7, ink)
		box(23, 14, 15, 5, 0xfaba3c)
		for _, x := range []int{22, 29, 36} {
			box(x, 10, 3, 6, ink)
			box(x+1, 11, 1, 6, 0xffdb52)
		}
		box(29, 16, 3, 2, 0xe94064)
	}
	if hat == 3 {
		box(29, 12, 2, 7, ink)
		oval(25, 11, 4, 2, 0x428956)
		oval(34, 9, 4, 3, 0x68c566)
		box(33, 8, 3, 1, cream)
	}
	if hat == 4 {
		box(18, 16, 24, 3, ink)
		box(22, 5, 16, 12, ink)
		box(22, 13, 16, 2, 0xd64467)
	}
	if hat == 5 {
		box(12, 27, 36, 2, ink)
		for _, x := range []int{15, 33} {
			box(x, 28, 13, 7, ink)
			box(x+2, 29, 3, 2, 0x8292bf)
		}
	}
	if hat == 6 {
		for _, x := range []int{31, 40} {
			oval(x, 20, 5, 4, 0xcc316f)
			box(x-2, 18, 3, 1, 0xffbbca)
		}
		oval(36, 20, 3, 3, 0xff739a)
	}
	if hat == 7 {
		for _, s := range []int{-1, 1} {
			for j := 0; j < 4; j++ {
				oval(30+s*(24-j), 41+j*2, 5-j, 3, 0xebfcff)
			}
		}
	}
	return im
}
func Scale(src image.Image, k int) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()*k, b.Dy()*k))
	if k <= 0 {
		return out
	}
	// Expand each source row once, then duplicate it without per-pixel interface calls.
	rgba, ok := src.(*image.RGBA)
	if !ok {
		rgba = image.NewRGBA(b)
		draw.Draw(rgba, b, src, b.Min, draw.Src)
	}
	for y := 0; y < b.Dy(); y++ {
		row := out.Pix[y*k*out.Stride:][:out.Stride]
		for x := 0; x < b.Dx(); x++ {
			offset := y*rgba.Stride + x*4
			pixel := rgba.Pix[offset : offset+4]
			for j := 0; j < k; j++ {
				copy(row[(x*k+j)*4:], pixel)
			}
		}
		for j := 1; j < k; j++ {
			copy(out.Pix[(y*k+j)*out.Stride:], row)
		}
	}
	return out
}
func PNG(seed int64, hat int) []byte {
	var b bytes.Buffer
	_ = fastPNG.Encode(&b, Scale(Cat(seed, hat), 8))
	return b.Bytes()
}
