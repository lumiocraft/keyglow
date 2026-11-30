package keys

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"os"
)

// FrameImage renders the model as an NRGBA image.
func FrameImage(m *Model, st Style, w, h, ss int) *image.NRGBA {
	c := NewCanvas(w, h, ss)
	Draw(c, st, m)
	return c.Downsample()
}

func quantize(img *image.NRGBA) *image.Paletted {
	pal := make(color.Palette, 0, 256)
	for r := 0; r < 6; r++ {
		for g := 0; g < 7; g++ {
			for b := 0; b < 6; b++ {
				pal = append(pal, color.RGBA{uint8(r * 51), uint8(g * 42), uint8(b * 51), 255})
			}
		}
	}
	p := image.NewPaletted(img.Bounds(), pal)
	draw.FloydSteinberg.Draw(p, p.Bounds(), img, image.Point{})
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
	return gif.EncodeAll(fh, &gif.GIF{Image: frames, Delay: delays})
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
