package main

import "math"

func heart(x, y, s int) {
	for i, row := range []string{"01100110", "12211221", "12322221", "12222221", "01222210", "00122100", "00011000"} {
		for j, b := range row {
			if b != '0' {
				box(x+(j-4)*s, y+(i-3)*s, s, s, []int{0, ink, red, cream}[b-'0'])
			}
		}
	}
}
func coin(x, y, r int) {
	oval(x, y, r, r, ink)
	oval(x, y, r-2, r-2, gold)
	oval(x, y, r-4, r-4, 0xd37640)
	oval(x, y-1, r-5, r-5, gold)
	box(x-1, y-r/2, 3, r, cream)
	star(x-r/2, y-r/2, 2, white)
}
func rim(x, y, r int) {
	for i, c := range []int{ink, wood, gold, cream, ink, pine} {
		a := r - []int{0, 2, 4, 5, 7, 9}[i]
		oval(x, y, a, a, c)
	}
}
func compass() {
	frame(77, 10, 15, 12, gold)
	box(81, 14, 7, 6, plum)
	rim(84, 48, 31)
	for i := 0; i < 8; i++ {
		a := math.Pi * float64(i) / 4
		x, y := int(math.Cos(a)*18), int(math.Sin(a)*18)
		line(83+x, 47+y, 83+x*4/5, 47+y*4/5, 2, cream)
	}
	for i := 0; i < 22; i++ {
		w := (22 - i) / 3
		box(84+i/2-w, 48-i, 2*w+1, 1, coral)
		box(84-i/2-w, 48+i, 2*w+1, 1, white)
	}
	oval(84, 48, 5, 5, ink)
	oval(84, 48, 3, 3, gold)
}
func gear(x, y, r int) {
	for i := 0; i < 8; i++ {
		a := math.Pi * float64(i) / 4
		u, v := int(math.Cos(a)*float64(r)), int(math.Sin(a)*float64(r))
		line(x+u-6, y+v-6, x+u/2-6, y+v/2-6, 13, ink)
		line(x+u-4, y+v-4, x+u/2-4, y+v/2-4, 9, gold)
	}
	oval(x, y, r-2, r-2, gold)
	oval(x, y, r-6, r-6, wood)
	oval(x, y, r-8, r-8, peach)
	oval(x, y, 8, 8, ink)
	oval(x, y, 5, 5, plum)
}
func gem() {
	for y := 0; y < 49; y++ {
		w := min(19+y, (49-y)*10/11)
		box(84-w, 23+y, 2*w+1, 1, ink)
		if y < 3 || w < 4 {
			continue
		}
		w -= 3
		box(84-w, 23+y, w, 1, 0x9278f3)
		box(84, 23+y, w+1, 1, 0x5945bb)
		a := min(w, (48-y)/2)
		box(84-a, 23+y, a*2, 1, 0xc3b4ff)
		if y < 14 {
			box(84-w, 23+y, 2*w+1, 1, 0x89dcff)
			box(84-y, 23+y, 2*y, 1, white)
		}
		if y == 14 {
			box(84-w, 23+y, 2*w, 2, white)
		}
	}
	star(62, 34, 5, white)
}
func chest(gift bool) {
	frame(52, 37, 64, 40, red)
	box(55, 40, 57, 32, coral)
	frame(48, 30, 72, 17, wood)
	box(51, 33, 66, 8, peach)
	if gift {
		for _, x := range []int{73, 95} {
			oval(x, 23, 12, 9, ink)
			oval(x, 23, 10, 7, gold)
			oval(x, 24, 5, 3, wood)
		}
		box(78, 26, 12, 49, gold)
		box(79, 26, 3, 48, cream)
	} else {
		for _, x := range []int{59, 102} {
			box(x, 32, 7, 43, gold)
			box(x, 32, 2, 43, cream)
		}
		frame(76, 42, 16, 16, gold)
		box(82, 47, 4, 7, ink)
	}
}
func book(closed bool) {
	frame(46, 27, 76, 48, wood)
	frame(49, 23, 70, 47, cream)
	if closed {
		frame(52, 20, 69, 49, teal)
		box(59, 22, 3, 45, pine)
		box(66, 25, 50, 39, mint)
		box(68, 27, 46, 35, teal)
		star(91, 44, 11, cream)
		return
	}
	box(83, 25, 3, 43, peach)
	for y := 32; y < 61; y += 6 {
		box(90, y, 21-y%4, 2, wood)
		box(55, y, 20, 2, wood)
	}
	box(73, 24, 6, 26, red)
}
func letter() {
	frame(47, 29, 74, 46, peach)
	for i := 0; i < 22; i++ {
		box(50+i*3/2, 31+i, 68-3*i, 1, cream)
	}
	line(49, 31, 83, 54, 2, wood)
	line(117, 31, 83, 54, 2, wood)
	line(49, 71, 74, 49, 2, wood)
	line(117, 71, 92, 49, 2, wood)
	oval(84, 54, 9, 9, wood)
	oval(84, 53, 7, 7, red)
	star(84, 52, 3, cream)
}
func crown() {
	for x := 0; x <= 60; x++ {
		h := int(math.Abs(float64(x%30 - 15)))
		box(54+x, 43-h, 1, 29+h, ink)
		if x > 2 && x < 58 {
			box(54+x, 49-h, 1, 19+h, gold)
		}
	}
	for _, x := range []int{54, 84, 114} {
		oval(x, 28, 5, 5, ink)
		oval(x, 28, 3, 3, cream)
	}
	frame(52, 64, 65, 11, gold)
	box(55, 66, 59, 2, cream)
	for i, c := range []int{teal, red, teal} {
		oval(66+i*18, 55, 5, 6, wood)
		oval(66+i*18, 54, 4, 5, c)
		box(64+i*18, 51, 2, 2, white)
	}
}
func yarn(x, y, r, base, light int) {
	oval(x, y, r+2, r+2, ink)
	oval(x, y, r, r, base)
	for j := -r; j <= r; j++ {
		for i := -r; i <= r; i++ {
			if i*i+j*j > r*r {
				continue
			}
			v := i + j + j*j/(r*2)
			if i-j > r/3 {
				v = i - j + i*i/(r*2)
			}
			if (v+6*r)%6 < 2 {
				box(x+i, y+j, 1, 1, light)
			}
		}
	}
	box(x-r/2, y-r/2, 5, 2, cream)
}
func tower() {
	frame(65, 30, 39, 48, wood)
	for i := 0; i < 23; i++ {
		box(84-i, 8+i, 2*i+1, 4, ink)
		box(84-i, 9+i, i, 2, 0x95619b)
	}
	star(84, 8, 3, gold)
	oval(84, 47, 15, 15, ink)
	oval(84, 47, 13, 13, gold)
	oval(84, 47, 11, 11, cream)
	line(83, 46, 83, 38, 2, ink)
	line(83, 46, 90, 50, 2, ink)
	for x := 71; x <= 95; x += 10 {
		box(x, 65, 6, 10, ink)
		box(x+1, 66, 4, 7, gold)
	}
	bush(28, 74)
	bush(111, 74)
}
func scene(name string) {
	switch name {
	case "house", "home", "shelter":
		house(name == "shelter")
		return
	case "shop", "bazaar":
		stall(name == "shop")
		return
	case "town":
		tower()
		return
	case "rooftop", "cats":
		line(14, 79, 43, 79, 2, coral)
		line(43, 79, 54, 70, 2, coral)
		yarn(72, 52, 24, red, coral)
		yarn(106, 60, 16, teal, mint)
		line(107, 75, 119, 80, 2, mint)
		line(119, 80, 146, 80, 2, mint)
	case "jewel", "profile":
		gem()
	case "journey", "expedition":
		compass()
	case "workshop", "admin", "setup":
		gear(70, 44, 24)
		gear(109, 57, 15)
	case "daily", "donate":
		chest(true)
	case "inventory", "capsule", "buy":
		chest(false)
	case "legends", "dex", "news", "quests", "history", "legend":
		book(name == "legends" || name == "dex" || name == "legend")
	case "mail", "postcard", "offers":
		letter()
	case "top", "king", "achievements", "vote":
		crown()
	case "friends", "breed", "like", "rescue":
		heart(84, 48, 7)
	case "weather":
		oval(98, 36, 19, 19, gold)
		for _, c := range []int{ink, cream, white} {
			y := 0
			if c == cream {
				y = -3
			} else if c == white {
				y = -6
			}
			oval(70, 49+y, 17, 16, c)
			oval(90, 52+y, 14, 13, c)
			oval(56, 55+y, 11, 10, c)
			box(55, 51+y, 38, 15, c)
		}
		for x := 56; x < 103; x += 12 {
			line(x, 70, x-4, 77, 3, mint)
		}
	case "market", "sell", "bid", "purchase", "trade":
		for _, x := range []int{59, 109} {
			for i := 0; i < 4; i++ {
				oval(x, 72-i*5, 16, 6, ink)
				oval(x, 71-i*5, 14, 4, gold)
			}
		}
		coin(84, 48, 26)
	case "star", "favorites":
		rim(84, 48, 29)
		for i := -16; i <= 16; i++ {
			w := int(16 - math.Sqrt(math.Abs(float64(i))*16))
			box(84-w, 48+i, 2*w+1, 1, gold)
		}
		star(84, 48, 8, white)
	case "stop", "cancel", "decline", "accept":
		rim(84, 48, 29)
		if name == "accept" {
			line(68, 46, 79, 57, 5, mint)
			line(79, 57, 94, 35, 5, mint)
		} else {
			line(71, 35, 93, 57, 5, coral)
			line(71, 57, 93, 35, 5, coral)
		}
	case "equip", "decorate":
		frame(60, 25, 48, 42, plum)
		box(62, 49, 44, 11, red)
		frame(45, 60, 78, 13, plum)
		box(48, 62, 72, 2, 0x976895)
		star(98, 52, 5, gold)
	case "return", "album":
		frame(50, 27, 68, 49, teal)
		frame(58, 20, 20, 11, plum)
		box(52, 37, 64, 5, mint)
		rim(84, 51, 21)
		oval(81, 47, 5, 4, mint)
		box(104, 31, 9, 4, cream)
	case "inspect":
		line(89, 52, 111, 74, 9, ink)
		line(91, 54, 113, 76, 5, wood)
		rim(75, 41, 26)
		oval(75, 41, 16, 16, teal)
		star(68, 34, 5, white)
	default:
		panic(name)
	}
	for _, p := range [][2]int{{32, 47}, {47, 20}, {123, 48}, {137, 58}, {38, 62}, {113, 12}} {
		star(p[0], p[1], 2+p[0]%2, cream)
	}
}
