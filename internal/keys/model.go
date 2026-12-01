package keys

import "math"

// Cap is one key on the strip.
type Cap struct {
	Label string
	Down  bool
	Age   float64 // seconds since it was pressed
	Mouse bool
}

// Model keeps the last few key presses, the typing speed and the combo. It
// holds labels only, never a full log, and has no Windows code.
type Model struct {
	Caps    []Cap
	Combo   int
	Best    int
	Total   int
	Mask    bool
	t       float64
	hits    []float64 // times of recent character presses
	sinceKy float64
	pulse   float64
	fill    float64
	flash   float64
	mile    float64
}

// MaxCaps is how many keys stay on the strip.
const MaxCaps = 7

// NewModel starts an empty strip.
func NewModel() *Model { return &Model{sinceKy: 9} }

// Press records a key going down. chars marks letters, digits and punctuation,
// which count toward words per minute.
func (m *Model) Press(label string, chars bool, mouse bool) {
	if m.Mask && chars {
		label = "*"
	}
	m.Caps = append(m.Caps, Cap{Label: label, Down: true, Mouse: mouse})
	if len(m.Caps) > MaxCaps {
		m.Caps = m.Caps[len(m.Caps)-MaxCaps:]
	}
	m.Total++
	if chars {
		m.hits = append(m.hits, m.t)
	}
	if m.sinceKy < 1.0 {
		m.Combo++
	} else {
		m.Combo = 1
	}
	m.sinceKy = 0
	if m.Combo > m.Best {
		m.Best = m.Combo
	}
	m.pulse = 1
	m.flash = 1
	if m.Combo > 0 && m.Combo%25 == 0 {
		m.mile = 1.2
	}
}

// Release marks the newest cap with that label as released.
func (m *Model) Release(label string, chars bool) {
	if m.Mask && chars {
		label = "*"
	}
	for i := len(m.Caps) - 1; i >= 0; i-- {
		if m.Caps[i].Label == label && m.Caps[i].Down {
			m.Caps[i].Down = false
			return
		}
	}
}

// Update advances time by dt seconds.
func (m *Model) Update(dt float64) {
	if dt <= 0 {
		return
	}
	if dt > 0.1 {
		dt = 0.1
	}
	m.t += dt
	m.sinceKy += dt
	m.pulse *= math.Exp(-8 * dt)
	m.flash *= math.Exp(-5 * dt)
	m.mile = math.Max(0, m.mile-dt)
	keep := m.Caps[:0]
	for _, c := range m.Caps {
		c.Age += dt
		if c.Down && c.Age > 20 { // a lost key-up must not stick forever
			c.Down = false
		}
		if !c.Down && c.Age > 3.2 {
			continue
		}
		keep = append(keep, c)
	}
	m.Caps = keep
	cut := 0
	for cut < len(m.hits) && m.t-m.hits[cut] > 10 {
		cut++
	}
	m.hits = m.hits[cut:]
	if m.sinceKy > 1.5 {
		m.Combo = 0
	}
	target := float64(m.Combo%25) / 25
	m.fill += (target - m.fill) * math.Min(1, dt*8)
}

// WPM is words per minute over the last ten seconds (five characters a word).
func (m *Model) WPM() int {
	return int(math.Round(float64(len(m.hits)) * 6 / 5))
}

// Fill is the combo bar, 0..1.
func (m *Model) Fill() float64 { return m.fill }

// Pulse is 1 right after a key press and decays quickly.
func (m *Model) Pulse() float64 { return m.pulse }

// Flash is a 0 to 1 level that jumps on a key press and fades out. The renderer does not use it; it is kept for tests and callers.
func (m *Model) Flash() float64 { return m.flash }

// Milestone is above zero for a moment after every 25th key of a combo.
func (m *Model) Milestone() float64 { return m.mile }

// Time is the model clock in seconds.
func (m *Model) Time() float64 { return m.t }
