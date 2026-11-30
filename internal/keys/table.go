package keys

// Key is one watched key: its Windows virtual-key code, the label shown on
// the strip and whether it counts as a typed character.
type Key struct {
	VK    int
	Label string
	Chars bool
	Mouse bool
}

// Table lists every key the strip can show. Anything not listed is ignored.
var Table = buildTable()

func buildTable() []Key {
	t := []Key{
		{0x01, "L CLICK", false, true}, {0x02, "R CLICK", false, true}, {0x04, "M CLICK", false, true},
		{0x08, "BKSP", false, false}, {0x09, "TAB", false, false}, {0x0D, "ENTER", false, false},
		{0x10, "SHIFT", false, false}, {0x11, "CTRL", false, false}, {0x12, "ALT", false, false},
		{0x14, "CAPS", false, false}, {0x1B, "ESC", false, false}, {0x20, "SPACE", true, false},
		{0x25, "LEFT", false, false}, {0x26, "UP", false, false}, {0x27, "RIGHT", false, false}, {0x28, "DOWN", false, false},
		{0x2E, "DEL", false, false}, {0x5B, "WIN", false, false},
		{0xBA, ";", true, false}, {0xBB, "=", true, false}, {0xBC, ",", true, false}, {0xBD, "-", true, false},
		{0xBE, ".", true, false}, {0xBF, "/", true, false}, {0xC0, "`", true, false},
		{0xDB, "[", true, false}, {0xDC, "\\", true, false}, {0xDD, "]", true, false}, {0xDE, "'", true, false},
	}
	for c := 0x30; c <= 0x39; c++ {
		t = append(t, Key{c, string(rune(c)), true, false})
	}
	for c := 0x41; c <= 0x5A; c++ {
		t = append(t, Key{c, string(rune(c)), true, false})
	}
	for i := 0; i < 12; i++ {
		t = append(t, Key{0x70 + i, "F" + itoa(i+1), false, false})
	}
	return t
}
