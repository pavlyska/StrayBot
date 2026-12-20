package main

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"stray/internal/art"
)

func main() {
	im := image.NewRGBA(image.Rect(0, 0, 276, 140))
	draw.Draw(im, im.Bounds(), image.NewUniform(image.Black), image.Point{}, draw.Src)
	for i, seed := range []int64{12, 48, 123, 327, 76, 15, 999, 41} {
		x, y := 4+i%4*68, 4+i/4*68
		draw.Draw(im, image.Rect(x, y, x+64, y+64), art.Cat(seed, i%4), image.Point{}, draw.Src)
	}
	f, e := os.Create("gallery.png")
	if e != nil {
		panic(e)
	}
	defer f.Close()
	if e = png.Encode(f, art.Scale(im, 4)); e != nil {
		panic(e)
	}
}
