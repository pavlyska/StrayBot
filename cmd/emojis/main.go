// Run go generate ./assets to rebuild Stray's transparent pixel sprites.
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strings"

	"stray/internal/icons"
)

var palette = map[rune]uint32{
	'w': 0xfff5dc, 'y': 0xffcf59, 'o': 0xd67a38, 'r': 0xbd405e, 'p': 0xff8192,
	'c': 0x7cedf2, 'b': 0x4487cd, 'g': 0x74e9ad, 't': 0x26867e, 'v': 0x957ad2, 'd': 0x463765,
}

// Each row is separated by a slash. Dots are transparent.
var sprites = map[string]string{
	"coin":    "...yyyyyy/..ywwwwwwy/.ywyoooooyy/ywyoyyyyyooy/ywoyyywyyyooy/ywoyywwwyyoyy/ywoyyywyyyoyy/yyoyyywyyyoyy/yyoyywwwyyoyo/.yyoyyyyyooyo/..yyoooooyoo/...yyyyyyoo/....oooooo",
	"fish":    ".....bbb/....bccb/..cccccccc...c/.cwwwwccccb.cc/cwcddccccccccc/cccddcccbbccbc/wwcccccbccbbbc/.wwwwwwccbb.bb/..bbbbbbbb...b/.....bb",
	"gem":     "...ccccccc/..cwwwccwwc/.cwwwwccwwbc/ccccccccccccc/bbbwwwwwwwbbb/.bbbwwwwwbbb/..bbbwwwbbb/...bbwcbbb/....bcbbb/.....cbb/......b",
	"paw":     "...pp..pp/..pwwppwwp/..prrppprp/pp.rr..rr.pp/wp........pw/pr...pp...rp/.r..pwwp..r/...pwwppp/..pppppppp/.pppppppppr/.rppprrpppr/..rrr..rrr",
	"home":    "......r...oo/.....rpr..oo/....rpppr.oo/...rppppprro/..rppwwpppr/.rppwwwwpppr/rppwwwwwwpppr/.oyyyyyyyyyo/.owwcwwwccwo/.owwcwwwccwo/.owwwdddwwwo/.oyyydodyyyo/.oooodddoooo",
	"market":  "......y/.....ywy/..yyyyyyyyy/.o....o....o/.o....o....o/o.o...o...o.o/o.o...o...o.o/yyyyy.o.yyyyy/.ooo..o..ooo/......y/.....yyy/...yyyyyyy/...ooooooo",
	"compass": "....yyyyy/..yywwwwwyy/.ywbbbbbbbwy/.wbbbcbbbpbw/ywbbbcbbprbwy/ywbbbbbprbbwy/ywcccbyrbccwy/ywbbbwbbbbbyy/ywbbwwbcbbbyy/.ybwwbbcbbyy/.yybbbbbbbyy/..yyyyyyyyy/....ooooo",
	"moon":    "....yyy/..ywwy/.ywwy/.ywy/ywwy/ywwy/ywwy/ywwwy/.ywwwy....y/.oywwwyyyyy/..oyyyyyyo/...oooooo",
	"gear":    ".....ccc/.cc..cwc..cc/.cwcccccccwc/..ccccccccc/..ccbbbbbcc/cccbb...bbccc/cwcb.....bcwc/cccbb...bbccc/..ccbbbbbcc/..bcccccccb/.bccbbbbbccb/.bb..bcb..bb/.....bbb",
	"hat":     "..vvvvvvvvv/..vwwvvvddd/..vwvvvvddd/..vvvvvvddd/..vvvvvvddd/..vvvvvvddd/..pppppprrr/..rrrrrrrrr/vvvvvvvvvvvvv/ddddddddddddd/.ddddddddddd",
	"shades":  "vvvvvvvvvvvvv/dccccddddcccd/dcwcccdccwwcd/dwccbddcwwcbd/.ccbbd.dccbbd/.bbbd...dbbd",
	"bow":     "pp.........pp/pwpp.....ppwp/pwwpp...ppwwp/ppppprrrppppp/prrrppwpprrrp/ppppprrrppppp/rpppr...rpppr/rr.rp...pr.rr/...pp...pp/..rpp...ppr/..rr.....rr",
	"wings":   "w...........w/ww.........ww/www.......www/wwww.....wwww/wcwww...wwwcw/.wwwww.wwwww/.wcwww.wwwcw/..wwww.wwww/..cwww.wwwc/...cww.wwc/....c...c",
	"ocean":   "......wwww/....wwccccww/...wcccbbbcw/..wcccbb..cw/.wcccbb....w/.wccbb/wwccbb.....ww/cccbbb....wcc/ccbbbbwwwcccb/bbbbccccccbbb/..bbbbbbbbb",
	"sofa":    "..ppppppppp/.ppwwpppwwpp/.pppprrrpppp/.pppprrrpppp/ppppprrrppppp/pwprrrrrrrpwp/pppwwwwwwwppp/prppppppppprp/rrrrrrrrrrrrr/.dd.......dd",
	"tank":    "vvvvvvvvvvvvv/bwwcccccccccb/bwcccccwccccb/bcccyyccccgcb/bccyydycycgcb/bccoyyyygcggb/bcccooccycgtb/bcgbbbbbbggtb/booyyooyyyoyb/ddddddddddddd",
	"plant":   ".......ggg/...gg.gwgg/..gwggggtt/..gggttt/....gt..gggg/gggg.t.gwggt/gwgggttggtt/.ttggtgtt/.....t/..ooooooo/..oyyyyyyo/...oyyyyo/...oooooo",
	"tree":    "......y/.....ywy/......y/.....ggg/....gwggg/...ggggppg/..ggyyggggt/....ggggg/...gggppgg/..gwggggyyg/.gggppgggggt/ttttttttttttt/.....oo",
	"heart":   "..ppp...ppp/.pwwwp.ppppp/pwwpppppppppr/pwppppppppppr/ppppppppppppr/ppppppppppprr/.ppppppppprr/..ppppppprr/...ppppprr/....ppprr/.....prr/......r",
	"gift":    "...pp...pp/..pwwp.pwwp/..ppppppppp/yyyyypppyyyyy/ywwwypppywwwy/ooooorrrorooo/.yyyypppyyyy/.ywwypppyyyo/.ywwypppyyyo/.yyyypppyyyo/.yyyypppyyyo/.oooorrroroo",
	"box":     ".....yyy/...yywwwyy/.yywwwwwyyy/yyywwwyyyooo/oyyyyyyoooyo/oyyyyyooyyyo/oyyyyyooyyyo/oyyyyyooyooo/oyyyyyooyooo/.oyyyyooooo/...oyyooo/.....oo",
	"shop":    "....yyyyy/...yw...yy/...yw...yy/.ppppppppppp/.pwwpppppprr/.pwppppppprr/.ppppywypprr/ppppyyyyypppr/pppppyyyppppr/ppppypypypppr/rrrrrrrrrrrrr",
	"book":    ".wwww...wwww/wwwwwy.ywwwww/wyyyyyoyyyyyw/wwwwyyoywwwww/wooowyoyoooww/wwwwyyoywwwww/wooowyoyoooww/wwwwyyoywwwww/wwwwwyoywwwww/rrrrrro",
	"crown":   "......y/y....ywy....y/yy...yyy...yy/ywy.yyyyy.ywy/ywwyyyyyyywwy/yyyyyyryyyyyy/.yyyyrwryyyy/.oyyyyryyyyo/.ooooooooooo/.ywwyyyyyyyy/.ooooooooooo",
	"fire":    "......o/.....oo/.....oyo/....oyyo/..o.oyyyo/..ooyyyyo.o/.royywyyooro/.royywwyyyor/rooywwwwyyor/roywwwwwwyor/.roywwwwyor/..rooyyyor/...rrrrrr",
	"star":    "......y/.....ywy/.....ywy/....ywwwy/yyyyywwwyyyyy/.ywwwwyyyyyo/..yyyyyyyyo/...yyyyyyo/...yyyyyyo/..yyyyyyyyo/..yyyo.oyyo/..yo.....oo",
	"search":  "...bbbbb/..bcccccb/.bcwwccccb/bcwwcccccb/bcwccccccb/bcccccccbc/bccccccbbb/.bcccbbbbb/..bbbbbb.oo/.........oyo/..........oyo/...........oo",
	"camera":  "...vvvvv....y/..vcccccv..yy/vvvvvvvvvvvvv/vwwvvbbbvvppv/vvvvbcwcbvvvv/dddbccwcbbddd/dddbcccccbdvd/dddbbcccbbdvd/ddddbbbbbddvd/ddddddddddddd",
	"mail":    "wwwwwwwwwwwww/ywwwwwwwwwwwy/yywwwwwwwwwyy/wwyywwwwwyyww/wwwyyrrryywww/wwwwrpwprwwww/wwwyrppprywww/wwyywrrrwyyww/wyywwwwwwwyyw/yyyyyyyyyyyyy",
	"yes":     "..........gg/.........gwgg/........gwwgt/.......gwwgt/.gg...gwwgt/gwwg.gwwgt/ggwwgwwgt/.ggwwwgt/..ggwgt/...ggt",
	"no":      ".pp......pp/pwwp....pwwp/ppwwp..pwwpr/.ppwwppwwpr/..ppwwwwpr/...ppwwpr/..ppwwwwpr/.ppwwppwwpr/ppwwp..pwwpr/ppwp....pwpr/.rr......rr",
	"yarn":    "....pppp/..ppwwpprp/.ppwwpprppr/ppwwpprpprp/ppwpprpprpr/pppprpprprr/prpprprprpr/.prpprprprr/..prpprprr/...rrrrrr.pp/........rrr",
	"cup":     "..yyyyyyyyy/yyywwyyyyyyyy/y.ywyyyyyyo.y/y.ywyyyyyyo.y/.yyyyyyyyyoy/..oyyyyyyoo/....oyyyo/.....oyo/.....oyo/....yyyyy/...vvvvvvv/..ddddddddd",
	"sun":     "......y/..y...y...y/...y.....y/....yyyyy/...ywwwyyy/..ywwwyyyyy/yyywwyyyyyyyy/..yyyyyyyyy/...yyyyyyo/....yoooo/...y.....y/..y...y...y/......y",
	"hammer":  "....cccc/...cwwwcc/..cwwwcccb/..cwccbcccb/...ccbybcccb/....byyobbb/....yyo/...yyo/..yyo/.yyo/yyo/oo",
	"swap":    ".......g/.......gg/gggggggggg/wwwwwwggggg/gggggggggg/.......gg/.......g/....c/...cc/..cccccccccc/.ccccccccccc/..bbbbbbbbbb/...bb/....b",
	"scroll":  "..yyyyyyyyyyy/.ywwwwwwwwyyo/.ywwwwwwwwyoo/.ywooooowwy/.ywwwwwwwwy/.ywoooowwwy/.ywwwwwwwwy/.ywwwwwrrry/.ywwwwrpwpr/yyyyyyyrrry/oyyyyyyrpry/.oooooor.r",
	"menu":    ".ccccccccccc/cwwwwwwwwwwc/.bbbbbbbbbbb/./.ccccccccccc/cwwwwwwwwwwc/.bbbbbbbbbbb/./.ccccccccccc/cwwwwwwwwwwc/.bbbbbbbbbbb",
	"shelter": "......g/.....gwg/....gwggg/...gwggggg/..gwggggggg/.ggwwwwwwwgg/ggwwppwppwwgg/.twwpppppwwt/.twwwpppwwwt/.twwwwpwwwwt/.tyyyyyyyyyt/.ttttttttttt",
	"tag":     "......yyyyyy/.....yywwwyy/....yywwddwy/...yywwwddwy/..yywwwwwyyy/.yywwwwwyyy/yywwwwwyyy/oywwwwyyy/.oywwyyy/..oyyyy/...oyo",
}

func sprite(pattern string) *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, 128, 128))
	rows := strings.Split(pattern, "/")
	width := 0
	for _, row := range rows {
		width = max(width, len(row))
	}
	if width > 14 || len(rows) > 14 || width == 0 {
		panic(pattern)
	}
	// Draw the outline first so neighboring pixels share a continuous contour.
	for _, outline := range []bool{true, false} {
		for y, row := range rows {
			for x, ch := range row {
				if ch == '.' {
					continue
				}
				rgb, ok := palette[ch]
				if !ok {
					panic(pattern)
				}
				u, v := x*8+(128-width*8)/2, y*8+(128-len(rows)*8)/2
				rect := image.Rect(u, v, u+8, v+8)
				if outline {
					rect = rect.Inset(-6)
					rgb = 0x291e40
				}
				draw.Draw(im, rect, image.NewUniform(color.RGBA{byte(rgb >> 16), byte(rgb >> 8), byte(rgb), 255}), image.Point{}, draw.Src)
			}
		}
	}
	return im
}
func main() {
	if len(icons.Keys) > 50 || len(sprites) != len(icons.Keys) {
		panic("check emoji catalog")
	}
	if err := os.MkdirAll("emojis", 0755); err != nil {
		panic(err)
	}
	sheet := image.NewRGBA(image.Rect(0, 0, 8*144, ((len(icons.Keys)+7)/8)*144))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{43, 45, 58, 255}), image.Point{}, draw.Src)
	for i, key := range icons.Keys {
		im := sprite(sprites[key])
		save("emojis/"+key+".png", im)
		draw.Draw(sheet, im.Bounds().Add(image.Pt(i%8*144+8, i/8*144+8)), im, image.Point{}, draw.Over)
	}
	save("emoji-preview.png", sheet)
}
func save(path string, im image.Image) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	if err = png.Encode(f, im); err != nil {
		panic(err)
	}
	if err = f.Close(); err != nil {
		panic(err)
	}
}
