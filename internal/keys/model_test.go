package keys

import "testing"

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
