package keys

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
	"sort"
)

// FrameImage renders the model as an NRGBA image.
func FrameImage(m *Model, st Style, w, h, ss int) *image.NRGBA {
	c := NewCanvas(w, h, ss)
	Draw(c, st, m)
	return c.Downsample()
}

// quantize maps a frame onto the colours it actually uses (the 255 most
// common, reduced to 5 bits a channel). The stock 6x7x6 web grid used before
// put blue and purple dither dots into warm frames.
func quantize(img *image.NRGBA) *image.Paletted {
	type acc struct{ r, g, b, n int }
	hist := map[uint32]*acc{}
	for i := 0; i+3 < len(img.Pix); i += 4 {
		r, g, b := int(img.Pix[i]), int(img.Pix[i+1]), int(img.Pix[i+2])
		k := uint32(r>>3)<<10 | uint32(g>>3)<<5 | uint32(b>>3)
		a := hist[k]
		if a == nil {
			a = &acc{}
			hist[k] = a
		}
		a.r += r
		a.g += g
		a.b += b
		a.n++
	}
	keys := make([]uint32, 0, len(hist))
	for k := range hist {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if hist[keys[i]].n != hist[keys[j]].n {
			return hist[keys[i]].n > hist[keys[j]].n
		}
		return keys[i] < keys[j]
	})
	if len(keys) > 255 {
		keys = keys[:255]
	}
	pal := make(color.Palette, 0, 256)
	for _, k := range keys {
		a := hist[k]
		pal = append(pal, color.NRGBA{uint8(a.r / a.n), uint8(a.g / a.n), uint8(a.b / a.n), 255})
	}
	p := image.NewPaletted(img.Bounds(), pal)
	draw.Draw(p, p.Bounds(), img, image.Point{}, draw.Src)
	return p
}

type script struct {
	at    float64
	label string
	chars bool
	hold  float64
}

// demoScript is a made-up typing burst for the README clip.
func demoScript() []script {
	var s []script
	word := "WAIT FOR THE DROP"
	t := 0.2
	for _, r := range word {
		lab := string(r)
		if r == ' ' {
			lab = "SPACE"
		}
		s = append(s, script{t, lab, true, 0.09})
		t += 0.15
	}
	s = append(s, script{t + 0.1, "ENTER", false, 0.12})
	return s
}

func runDemo(m *Model, fps int, secs float64, sc []script, onFrame func(f int)) {
	dt := 1.0 / float64(fps)
	down := map[int]bool{}
	for f := 0; f < int(secs*float64(fps)); f++ {
		t := float64(f) * dt
		for i, e := range sc {
			if !down[i] && t >= e.at {
				m.Press(e.label, e.chars, false)
				down[i] = true
			}
			if down[i] && down[-i-1] == false && t >= e.at+e.hold {
				m.Release(e.label, e.chars)
				down[-i-1] = true
			}
		}
		m.Update(dt)
		onFrame(f)
	}
}

// WriteDemoGIF renders a short typing clip in three palettes.
func WriteDemoGIF(path string) error {
	const w, h, fps = 360, 120, 12
	var frames []*image.Paletted
	for _, p := range []int{0, 2, 1} {
		m := NewModel()
		st := Style{Palette: p, Bg: BgDark, Stats: true}
		runDemo(m, fps, 4.2, demoScript(), func(int) { frames = append(frames, quantize(FrameImage(m, st, w, h, 2))) })
	}
	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	delays := make([]int, len(frames))
	for i := range delays {
		delays[i] = 100 / fps
	}
	return gif.EncodeAll(fh, &gif.GIF{Image: frames, Delay: delays, LoopCount: 0})
}

// WriteSheet renders every palette, one per row.
func WriteSheet(path string) error {
	const cw, ch = 360, 110
	out := image.NewNRGBA(image.Rect(0, 0, cw*2, ch*4))
	for i := range Palettes {
		m := NewModel()
		runDemo(m, 12, 1.9, demoScript(), func(int) {})
		img := FrameImage(m, Style{Palette: i, Bg: BgDark, Stats: true, Round: i%2 == 1}, cw, ch, 2)
		gx, gy := i%2, i/2
		draw.Draw(out, image.Rect(gx*cw, gy*ch, gx*cw+cw, gy*ch+ch), img, image.Point{}, draw.Src)
	}
	fh, err := os.Create(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	return png.Encode(fh, out)
}
