package keys

import "math"

// Palette is one color theme.
type Palette struct {
	Key, Name string
	A, B, Hi  Color
	Core      Color
}

// Palettes lists every color theme, in menu order.
var Palettes = []Palette{
	{"ember", "Ember", RGB(0xFF7A1A), RGB(0xFFD23D), RGB(0xFFF1E0), RGB(0x1A0F08)},
	{"toxic", "Toxic", RGB(0x39FF14), RGB(0xB6FF3B), RGB(0xF0FFE0), RGB(0x06100A)},
	{"crimson", "Crimson", RGB(0xFF1744), RGB(0xFF8A3D), RGB(0xFFE9E3), RGB(0x14060A)},
	{"clay", "Clay", RGB(0xD9622B), RGB(0xE8C9A0), RGB(0xFFF4E8), RGB(0x180C06)},
	{"gold", "Gold", RGB(0xFFB400), RGB(0xFFF1A8), RGB(0xFFFBEA), RGB(0x120D04)},
	{"mono", "Mono", RGB(0xE8E2D8), RGB(0x7A7268), RGB(0xFFFFFF), RGB(0x0A0A09)},
	{"sakura", "Sakura", RGB(0xFF7EB6), RGB(0xFFD1E6), RGB(0xFFFFFF), RGB(0x2A1220)},
}

// legacyPalettes maps theme keys from earlier versions to their replacements,
// so a saved setting keeps working.
var legacyPalettes = map[string]string{"neon": "ember", "ice": "clay"}

// PaletteIndex finds a theme by key, following legacy names. Unknown keys give 0.
func PaletteIndex(key string) int {
	if n, ok := legacyPalettes[key]; ok {
		key = n
	}
	for i, p := range Palettes {
		if p.Key == key {
			return i
		}
	}
	return 0
}

// ValidPalette reports whether key names a theme, following legacy names.
func ValidPalette(key string) bool {
	if n, ok := legacyPalettes[key]; ok {
		key = n
	}
	for _, p := range Palettes {
		if p.Key == key {
			return true
		}
	}
	return false
}

// Background is what sits behind the strip.
type Background int

// Backgrounds.
const (
	BgNone Background = iota
	BgDark
	BgGreen
	BgLight
)

// Style says how a frame is drawn.
type Style struct {
	Palette int
	Bg      Background
	Stats   bool
	Round   bool // pill-shaped caps
}

func capWidth(label string, k float64) float64 {
	w := TextWidth(label, k) - k // trailing gap
	min := k * 9
	return math.Max(min, w+k*4)
}

// Draw paints the strip. The stage is c.W by c.H, about 3:1.
func Draw(c *Canvas, st Style, m *Model) {
	pal := Palettes[st.Palette%len(Palettes)]
	w, h := float64(c.W), float64(c.H)
	switch st.Bg {
	case BgDark:
		c.Fill(0, 0, w, h, RGB(0x1C1B19), func(x, y float64) bool { return true })
	case BgGreen:
		c.Fill(0, 0, w, h, RGB(0x00B140), func(x, y float64) bool { return true })
	case BgLight:
		c.Fill(0, 0, w, h, RGB(0xF4EDE1), func(x, y float64) bool { return true })
	}
	k := h * 0.03
	kStat := h * 0.03
	for tries := 0; tries < 3; tries++ {
		need := 0.0
		for _, cp := range m.Caps {
			need += capWidth(cp.Label, k) + k*1.6
		}
		need -= k * 1.6
		if need <= w*0.94 {
			break
		}
		k *= w * 0.94 / need
	}
	capH := k * 11
	y0 := h * 0.18
	if !st.Stats {
		y0 = (h - capH) / 2
	}
	// total width of the strip, to center it
	total := 0.0
	gap := k * 1.6
	for _, cp := range m.Caps {
		total += capWidth(cp.Label, k) + gap
	}
	x := (w - (total - gap)) / 2
	if total == 0 {
		DrawText(c, "TYPE SOMETHING", (w-TextWidth("TYPE SOMETHING", k))/2, y0+capH/2-k*3.5, k, pal.Hi.WithA(0.35))
	}
	for _, cp := range m.Caps {
		cw := capWidth(cp.Label, k)
		fade := 1.0
		if !cp.Down && cp.Age > 2.2 {
			fade = math.Max(0, 1-(cp.Age-2.2)/1.0)
		}
		lift := 0.0
		if cp.Down {
			lift = k * 0.9
		}
		col := pal.A
		if cp.Mouse {
			col = pal.B
		}
		rad := k * 2.2
		if st.Round {
			rad = capH / 2
		}
		face := pal.Core
		if cp.Down {
			face = Mix(pal.Core, col, 0.45)
		}
		face.A = fade
		c.RoundRect(x, y0+lift, x+cw, y0+capH+lift, rad, face)
		c.Ring(x+cw/2, y0+lift+capH/2, cw/2-k*0.2, capH/2-k*0.2, k*0.28, col.WithA(fade*(0.55+0.45*boolf(cp.Down))))
		tw := TextWidth(cp.Label, k) - k
		DrawText(c, cp.Label, x+(cw-tw)/2, y0+lift+(capH-7*k)/2, k, pal.Hi.WithA(fade))
		x += cw + gap
	}
	if st.Stats {
		drawStats(c, pal, m, w, h, kStat)
	}
}

func boolf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func drawStats(c *Canvas, pal Palette, m *Model, w, h, k float64) {
	ky := h * 0.70
	bw := w * 0.8
	x0 := (w - bw) / 2
	c.RoundRect(x0, ky+k*5, x0+bw, ky+k*6.6, k*0.8, pal.Hi.WithA(0.14))
	if m.Fill() > 0.01 {
		c.RoundRect(x0, ky+k*5, x0+bw*m.Fill(), ky+k*6.6, k*0.8, Mix(pal.A, pal.B, m.Fill()))
	}
	kk := k * 0.85 * (1 + 0.15*m.Pulse())
	if m.Milestone() > 0 {
		kk *= 1.2
	}
	txt := "COMBO"
	if m.Combo > 1 {
		txt = "COMBO X" + itoa(m.Combo)
	}
	col := pal.Hi
	if m.Milestone() > 0 {
		col = pal.B
	}
	DrawText(c, txt, x0, ky-kk*0.4, kk, col)
	wp := "WPM " + itoa(m.WPM())
	DrawText(c, wp, x0+bw-TextWidth(wp, k*0.85)+k*0.85, ky, k*0.85, pal.A)
}

func itoa(n int) string {
	if n <= 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
