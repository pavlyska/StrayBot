// Run with go generate ./assets. Draw at the same resolution as art.Scene.
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"stray/internal/art"
	"strings"
)

const (
	ink   = 0x302440
	plum  = 0x553657
	wood  = 0x955054
	red   = 0xc74e56
	coral = 0xf47b60
	peach = 0xffb476
	gold  = 0xffc257
	cream = 0xffebad
	white = 0xfff8de
	teal  = 0x31818a
	mint  = 0x71d6b1
	pine  = 0x26485a
)

var canvas *image.RGBA

func box(x, y, w, h, c int) {
	if w <= 0 || h <= 0 {
		return
	}
	draw.Draw(canvas, image.Rect(x, y, x+w, y+h), image.NewUniform(color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255}), image.Point{}, draw.Src)
}
func frame(x, y, w, h, c int) {
	box(x, y, w, h, ink)
	box(x+2, y+2, w-4, h-4, c)
}
func oval(x, y, w, h, c int) {
	for i := -h; i <= h; i++ {
		a := int(float64(w)*math.Sqrt(1-float64(i*i)/float64(h*h)) + .5)
		box(x-a, y+i, 2*a+1, 1, c)
	}
}
func line(x, y, u, v, w, c int) {
	n := int(math.Max(math.Abs(float64(x-u)), math.Abs(float64(y-v))))
	for i := 0; i <= n; i++ {
		box(x+(u-x)*i/max(1, n), y+(v-y)*i/max(1, n), w, w, c)
	}
}
func star(x, y, r, c int) {
	box(x-r, y, 2*r+1, 1, c)
	box(x, y-r, 1, 2*r+1, c)
	if r > 2 {
		box(x-1, y-1, 3, 3, c)
	}
}
func blend(a, b, i, n int) int {
	c := 0
	for _, s := range []int{0, 8, 16} {
		c |= (((a>>s&255)*(n-i) + (b>>s&255)*i) / n) << s
	}
	return c
}

type palette struct{ top, horizon, far, near, floor int }

var skies = []palette{
	{0xcc7459, 0xffc078, 0xb46970, 0x554263, 0x80648a},
	{0x559ac0, 0xffdf98, 0x739c94, 0x345568, 0x549579},
	{0x393061, 0xf59096, 0x835883, 0x493b70, 0x735982},
	{0xd56d62, 0xffd385, 0xb16a64, 0x774358, 0xbd7960},
	{0x3887aa, 0xffdc99, 0x7395a1, 0x37637a, 0x417b71},
	{0x231e50, 0x996cad, 0x59467d, 0x362952, 0x51436c},
	{0x48527b, 0xfaa076, 0x855678, 0x453556, 0x775064},
}

func background(p palette, theme, seed int) {
	night := theme == 5 || theme == 2
	for y := 0; y < 70; y++ {
		box(0, y, 168, 1, blend(p.top, p.horizon, y/5, 13))
	}
	sun := 130
	if seed%2 == 1 {
		sun = 36
	}
	if night {
		for i := 0; i < 60; i++ {
			star((i*71+seed*3)%168, i*i*11%47, i%3/2, cream)
		}
		oval(sun, 17, 10, 10, cream)
		oval(sun+4, 13, 9, 9, blend(p.top, p.horizon, 2, 13))
	} else {
		oval(sun, 19, 11, 11, cream)
	}
	for i := 0; i < 6; i++ {
		x := (i*61+seed*7)%197 - 18
		y := 9 + (i*17+seed)%29
		c := blend(p.top, p.horizon, min(13, y/5+3), 13)
		box(x, y, 28, 2, c)
		box(x+6, y-2, 14, 2, c)
		box(x+10, y-4, 6, 2, c)
		box(x+23, y+4, 10, 1, c)
	}
	if theme == 4 || theme == 1 {
		for _, x := range []int{9, 46, 99, 145} {
			y := 22 + x%17
			for j := 0; j < 68-y; j++ {
				box(x-j, y+j, j+1, 1, p.far)
				box(x, y+j, j, 1, blend(p.far, p.near, 1, 2))
				if j < 9 {
					box(x-j, y+j, 2*j+1, 1, cream)
				}
			}
		}
		for x := -5; x < 180; x += 8 {
			h := 14 + (x+9)*19%25
			for j := 0; j < h; j++ {
				w := (j%9 + j) / 5
				box(x-w, 68-h+j, 2*w+1, 1, p.near)
			}
		}
	} else {
		for layer, c := range []int{p.far, p.near} {
			for x := -6; x < 168; x += 12 + layer*5 {
				y := 28 + layer*10 + (x+20+seed)*7%19
				box(x, y, 13+layer*5, 69-y, c)
				box(x+3, y-3, 6, 4, c)
				if x%3 == 0 {
					box(x+5, y-10, 1, 9, c)
					box(x+4, y-10, 3, 1, coral)
				}
				for j := y + 4; j < 65; j += 6 {
					for k := x + 3; k < x+11+layer*5; k += 5 {
						if (j+k)%4 != 0 {
							box(k, j, 2, 3, blend(c, gold, layer+1, 3))
						}
					}
				}
			}
		}
	}
	box(0, 66, 168, 26, p.floor)
	box(0, 63, 168, 3, ink)
	box(0, 64, 168, 1, p.far)
	for i := 0; i < 49; i++ {
		box(i*71%168, 68+i*11%24, 2+i%7, 1, blend(p.floor, ink, 1, 4))
	}
	oval(84, 78, 43, 4, blend(p.floor, ink, 2, 3))
}
func bush(x, y int) {
	for i := 0; i < 6; i++ {
		u := x + i*6
		v := y - i*7%8
		oval(u, v, 8, 7, pine)
		oval(u-1, v-2, 7, 5, teal)
		box(u-4, v-6, 5, 2, mint)
		if i%2 == 1 {
			star(u, v-3, 1, cream)
		}
	}
}
func house(shelter bool) {
	for _, x := range []int{0, 117} {
		box(x, 59, 51, 3, wood)
		for i := x; i < x+51; i += 8 {
			box(i, 54, 5, 16, peach)
			box(i+1, 52, 3, 16, cream)
		}
		bush(x+5, 70)
	}
	frame(103, 17, 12, 25, wood)
	frame(101, 15, 16, 6, coral)
	frame(46, 39, 76, 39, peach)
	box(49, 44, 69, 26, cream)
	for i := 0; i < 24; i++ {
		w := i * 2
		box(84-w, 13+i, w*2+1, 9, ink)
	}
	for i := 0; i < 24; i++ {
		w := i * 2
		box(84-w, 16+i, w*2+1, 3, red)
		box(84-w, 16+i, w, 3, coral)
		box(84-w, 16+i, 2, 1, peach)
	}
	for i := 0; i < 18; i++ {
		box(84-i*2, 24+i, 4*i+1, 5, cream)
	}
	frame(73, 49, 22, 29, teal)
	box(76, 53, 15, 21, pine)
	box(77, 54, 13, 19, teal)
	box(87, 64, 2, 2, gold)
	for _, x := range []int{52, 99} {
		frame(x, 49, 17, 17, gold)
		box(x+2, 51, 13, 5, cream)
		box(x+7, 51, 2, 13, wood)
		box(x+2, 57, 13, 2, wood)
		box(x-1, 65, 19, 3, wood)
		box(x, 64, 16, 2, teal)
		for i := 0; i < 3; i++ {
			star(x+3+i*5, 63, 1, coral)
		}
	}
	if shelter {
		heart(84, 36, 1)
	} else {
		oval(84, 37, 6, 6, wood)
		oval(84, 37, 4, 4, teal)
		star(84, 37, 3, cream)
	}
	for i := 0; i < 4; i++ {
		box(71-i*3, 77+i*4, 26+i*6, 3, peach)
	}
}
func stall(shop bool) {
	frame(43, 27, 82, 52, wood)
	box(48, 35, 72, 29, plum)
	box(48, 39, 72, 2, ink)
	for i := 0; i < 9; i++ {
		x := 39 + i*10
		c := cream
		if i%2 == 0 {
			c = red
			if shop {
				c = teal
			}
		}
		for j := 0; j < 16; j++ {
			box(x+(4-i)*(16-j)/8, 18+j, 10, 1, c)
		}
		oval(x+4, 34, 5, 4, ink)
		oval(x+4, 33, 5, 4, blend(c, ink, 1, 5))
		box(x, 31, 10, 3, c)
	}
	frame(39, 60, 90, 19, wood)
	box(41, 62, 86, 3, peach)
	for x := 44; x < 126; x += 8 {
		box(x, 66, 2, 11, plum)
		box(x+2, 66, 1, 10, coral)
	}
	for i, c := range []int{coral, gold, mint} {
		x := 59 + 25*i
		if shop {
			frame(x-7, 45, 14, 13, c)
			frame(x-11, 54, 22, 6, c)
			box(x-5, 50, 10, 3, cream)
		} else {
			for j := 0; j < 3; j++ {
				u := x + (j-1)*7
				v := 55 - j%2*6
				oval(u, v, 5, 5, ink)
				oval(u, v, 4, 4, c)
				box(u-2, v-2, 2, 2, white)
				box(u, v-6, 3, 2, teal)
			}
		}
	}
	bush(0, 74)
	bush(137, 74)
}
func main() {
	if err := os.MkdirAll("menus", 0755); err != nil {
		panic(err)
	}
	groups := []string{
		"rooftop cats inspect dex friends breed top",
		"house decorate like inventory equip shop buy home",
		"jewel profile daily quests achievements",
		"bazaar market sell purchase bid cancel star favorites history trade offers accept decline",
		"journey expedition return album postcard mail capsule",
		"town weather news shelter donate rescue vote king legends legend",
		"workshop setup stop admin",
	}
	for theme, names := range groups {
		for seed, name := range strings.Fields(names) {
			canvas = image.NewRGBA(image.Rect(0, 0, 168, 92))
			background(skies[theme], theme, seed)
			scene(name)
			f, err := os.Create("menus/" + name + ".png")
			if err != nil {
				panic(err)
			}
			if err = png.Encode(f, art.Scale(canvas, 5)); err != nil {
				panic(err)
			}
			if err = f.Close(); err != nil {
				panic(err)
			}
		}
	}
}
