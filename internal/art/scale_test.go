package art

import (
	"image"
	"image/color"
	"testing"
)

func BenchmarkPortrait(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		PNG(int64(i), i%4)
	}
}
func BenchmarkRoom(b *testing.B) {
	b.ReportAllocs()
	cats := []Sprite{{Seed: 12}, {Seed: 48}, {Seed: 327}}
	for i := 0; i < b.N; i++ {
		Scene(464, 0, cats)
	}
}
func TestScalePixels(t *testing.T) {
	for _, bounds := range []image.Rectangle{image.Rect(0, 0, 9, 7), image.Rect(2, 3, 7, 9)} {
		src := image.NewRGBA(image.Rect(0, 0, 12, 12)).SubImage(bounds).(*image.RGBA)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				src.SetRGBA(x, y, color.RGBA{byte(x), byte(y), 30, 128})
			}
		}
		out := Scale(src, 5)
		for y := 0; y < out.Rect.Dy(); y++ {
			for x := 0; x < out.Rect.Dx(); x++ {
				if out.RGBAAt(x, y) != src.RGBAAt(bounds.Min.X+x/5, bounds.Min.Y+y/5) {
					t.Fatalf("incorrect scaled pixel %d,%d for %v", x, y, bounds)
				}
			}
		}
	}
}
