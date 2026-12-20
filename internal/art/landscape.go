package art

// Postcard backgrounds are drawn at native pixel resolution.
func landscape(r func(int, int, int, int, int), scene int) {
	sky := []int{0, 0xfea873, 0x745a98, 0x92dacf, 0xffcb90, 0x594e83, 0xed9267, 0x26204b}[scene]
	ground := []int{0, 0x74648c, 0x574975, 0x6da868, 0xc37859, 0x60466b, 0xe5a561, 0x827aa7}[scene]
	for y := 0; y < 68; y++ {
		r(0, y, 168, 1, shade(sky, .8+.02*float64(y/7)))
	}
	r(0, 66, 168, 26, ground)
	for i := 0; i < 38; i++ {
		r(i*71%168, 68+i*11%24, 3+i%6, 1, shade(ground, .77))
	}
	if scene == 2 || scene == 5 || scene == 7 {
		for i := 0; i < 58; i++ {
			x, y := i*71%168, i*13%54
			r(x, y, 1, 1, 0xffdfaa)
			if i%9 == 0 {
				r(x-1, y, 3, 1, 0xfff0cc)
				r(x, y-1, 1, 3, 0xfff0cc)
			}
		}
	}
	for j := -9; j <= 9; j++ {
		w := min(9, 13-abs(j))
		r(129-w, 18+j, 2*w, 1, 0xffe6aa)
	}
	switch scene {
	case 1, 2:
		for x := 0; x < 168; x += 16 {
			y := 22 + x*7%25
			r(x, y, 16, 66-y, shade(ground, .68))
			for j := y + 4; j < 60; j += 7 {
				r(x+3, j, 3, 4, 0xffbd72)
				r(x+10, j, 3, 4, 0xf5a07b)
			}
		}
		r(0, 60, 168, 4, 0x362b4c)
	case 3:
		for _, x := range []int{9, 27, 54, 104, 144, 157} {
			r(x, 28, 5, 39, 0x96534f)
			for j := 0; j < 7; j++ {
				w := min(14, 7+j*2)
				r(x+2-w, 12+x%15+4*j, w*2, 5, 0x3c8862)
			}
			r(x-5, 24+x%15, 3, 3, 0xff8962)
		}
	case 4:
		for x := 0; x < 168; x += 42 {
			r(x, 26, 40, 40, 0x784658)
			r(x, 48, 40, 18, 0xc26c4f)
			for j := 0; j < 5; j++ {
				col := 0xffecb9
				if j%2 == 0 {
					col = 0xe95a51
				}
				r(x+j*8, 18, 8, 13, col)
				r(x+j*8+1, 31, 6, 2, col)
				r(x+j*8+2, 43, 5, 5, 0xf6a849)
			}
		}
	case 5:
		for _, x := range []int{12, 56, 100} {
			r(x, 27, 44, 40, 0x362a4e)
			for j := 0; j < 12; j++ {
				r(x+22-j*2, 5+j*2, j*4, 2, 0x271f43)
			}
			for j := 0; j < 4; j++ {
				r(x+4+j*10, 33, 5, 10, 0xfdb870)
			}
		}
	case 6:
		for _, x := range []int{28, 96, 145} {
			for j := 0; j < 24; j++ {
				r(x-j*2, 18+j*2, j*2, 2, 0xffca77)
				r(x, 18+j*2, 2*j, 2, 0xb96954)
			}
		}
	case 7:
		for j := -14; j <= 14; j++ {
			w := min(14, 20-abs(j))
			r(39-w, 20+j, w*2, 1, 0xcb76a2)
			if j%6 == 0 {
				r(39-w, 20+j, w*2, 1, 0xf793ab)
			}
		}
		for i := 0; i < 52; i++ {
			r(13+i, 26-i/4, 2, 2, 0xffcf88)
		}
		for x := 0; x < 168; x += 8 {
			h := x * 11 % 14
			r(x, 66-h, 8, h, ground)
		}
	}
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
