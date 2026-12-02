package keys

import (
	"image/color"
	"math"
	"testing"
)

func TestComboAndWPM(t *testing.T) {
	m := NewModel()
	for i := 0; i < 50; i++ {
		m.Press("A", true, false)
		m.Update(0.1)
		m.Release("A", true)
		m.Update(0.1)
	}
	if m.Combo < 30 {
		t.Fatalf("combo should build while typing, got %d", m.Combo)
	}
	if w := m.WPM(); w < 40 {
		t.Fatalf("wpm too low for 50 chars in 10s: %d", w)
	}
	for i := 0; i < 30; i++ {
		m.Update(0.1)
	}
	if m.Combo != 0 {
		t.Fatalf("combo should reset when typing stops, got %d", m.Combo)
	}
	if m.Best < 30 {
		t.Fatalf("best lost: %d", m.Best)
	}
}

func TestMaskHidesCharacters(t *testing.T) {
	m := NewModel()
	m.Mask = true
	m.Press("P", true, false)
	m.Press("ENTER", false, false)
	if m.Caps[0].Label != "*" || m.Caps[1].Label != "ENTER" {
		t.Fatalf("mask should hide characters only: %+v", m.Caps)
	}
}

func TestCapsAreBoundedAndExpire(t *testing.T) {
	m := NewModel()
	for i := 0; i < 40; i++ {
		m.Press("X", true, false)
		m.Release("X", true)
	}
	if len(m.Caps) > MaxCaps {
		t.Fatalf("too many caps: %d", len(m.Caps))
	}
	for i := 0; i < 50; i++ {
		m.Update(0.1)
	}
	if len(m.Caps) != 0 {
		t.Fatalf("caps should expire, %d left", len(m.Caps))
	}
}

func TestTableHasNoDuplicates(t *testing.T) {
	seen := map[int]bool{}
	for _, k := range Table {
		if seen[k.VK] {
			t.Fatalf("duplicate vk %x", k.VK)
		}
		seen[k.VK] = true
	}
}

func TestDrawAllPalettes(t *testing.T) {
	m := NewModel()
	m.Press("CTRL", false, false)
	m.Press("C", true, false)
	m.Press("L CLICK", false, true)
	for p := range Palettes {
		for _, bg := range []Background{BgNone, BgDark, BgGreen, BgLight} {
			c := NewCanvas(240, 80, 1)
			Draw(c, Style{Palette: p, Bg: bg, Stats: true, Round: p%2 == 0}, m)
		}
	}
}

func hueOf(v uint32) (float64, float64) {
	r, g, b := float64(v>>16&255)/255, float64(v>>8&255)/255, float64(v&255)/255
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	d := mx - mn
	if d == 0 {
		return 0, 0
	}
	var h float64
	switch mx {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, d / mx
}

func hex(c Color) uint32 {
	return uint32(c.R*255+0.5)<<16 | uint32(c.G*255+0.5)<<8 | uint32(c.B*255+0.5)
}

func TestNoColdHuesInAnyTheme(t *testing.T) {
	for _, p := range Palettes {
		for _, c := range []Color{p.A, p.B, p.Hi, p.Core} {
			h, sat := hueOf(hex(c))
			if sat > 0.1 && h >= 160 && h <= 305 {
				t.Errorf("theme %s uses %06X (hue %.0f), inside the banned cold range", p.Key, hex(c), h)
			}
		}
	}
}

func TestLegacyThemeKeys(t *testing.T) {
	if Palettes[PaletteIndex("neon")].Key != "ember" || Palettes[PaletteIndex("ice")].Key != "clay" {
		t.Fatal("old theme keys must map to their replacements")
	}
	if PaletteIndex("nope") != 0 || Palettes[PaletteIndex("gold")].Key != "gold" {
		t.Fatal("unknown key falls back to the first theme, known keys are found")
	}
}

func TestQuantizedFramesHaveNoColdColours(t *testing.T) {
	for i := range Palettes {
		m := NewModel()
		runDemo(m, 12, 1.5, demoScript(), func(int) {})
		p := quantize(FrameImage(m, Style{Palette: i, Bg: BgDark, Stats: true}, 360, 120, 2))
		for _, c := range p.Palette {
			n := color.NRGBAModel.Convert(c).(color.NRGBA)
			h, sat := hueOf(uint32(n.R)<<16 | uint32(n.G)<<8 | uint32(n.B))
			if sat > 0.15 && h >= 195 && h <= 305 {
				t.Fatalf("theme %s: cold colour %v (hue %.0f) in the GIF palette", Palettes[i].Key, n, h)
			}
		}
	}
}

func TestValidPalette(t *testing.T) {
	for _, k := range []string{"ember", "sakura", "neon", "ice"} {
		if !ValidPalette(k) {
			t.Errorf("%s should be valid", k)
		}
	}
	for _, k := range []string{"", "crimsn", "blue"} {
		if ValidPalette(k) {
			t.Errorf("%s should not be valid", k)
		}
	}
}
