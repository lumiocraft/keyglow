// Command lumio-keys shows the keys and mouse buttons you press as glowing
// keycaps on a small overlay, with a combo counter and live WPM. Made for
// screen recordings, tutorials and streams.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lumiocraft/lumio-keys/internal/keys"
)

var version = "dev"

type options struct {
	Palette, Bg string
	Clip, Mask  bool
}

func main() {
	var (
		showVersion = flag.Bool("version", false, "print the version and exit")
		palette     = flag.String("palette", "", "neon, toxic, crimson, ice, gold, mono or sakura")
		bg          = flag.String("bg", "", "background: transparent, dark, green or light")
		clip        = flag.Bool("clip", false, "clip mode: no tray icon, solid background for screen recordings")
		mask        = flag.Bool("mask", false, "hide letters and digits (shows * instead)")
		selftest    = flag.Bool("selftest", false, "run a short self-test and exit")
		makeAssets  = flag.Bool("gif", false, "render the demo GIF and palette sheet into assets/ and exit")
	)
	flag.Parse()
	if *showVersion {
		fmt.Println("lumio-keys", version)
		return
	}
	if *makeAssets {
		_ = os.MkdirAll("assets", 0o755)
		if err := keys.WriteDemoGIF(filepath.Join("assets", "demo.gif")); err != nil {
			fmt.Fprintln(os.Stderr, "gif:", err)
			os.Exit(1)
		}
		if err := keys.WriteSheet(filepath.Join("assets", "colors.png")); err != nil {
			fmt.Fprintln(os.Stderr, "sheet:", err)
			os.Exit(1)
		}
		fmt.Println("wrote assets/demo.gif and assets/colors.png")
		return
	}
	if *selftest {
		m := keys.NewModel()
		m.Press("A", true, false)
		img := keys.FrameImage(m, keys.Style{Bg: keys.BgDark, Stats: true}, 240, 80, 1)
		n := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				n++
			}
		}
		if n < 500 {
			fmt.Fprintln(os.Stderr, "selftest failed: renderer drew almost nothing")
			os.Exit(1)
		}
		if err := selftestOverlay(); err != nil {
			fmt.Fprintln(os.Stderr, "selftest failed:", err)
			os.Exit(1)
		}
		fmt.Println("selftest ok: renderer, model and overlay frames")
		return
	}
	if err := runOverlay(version, options{Palette: *palette, Bg: *bg, Clip: *clip, Mask: *mask}); err != nil {
		fmt.Fprintln(os.Stderr, "lumio-keys:", err)
		os.Exit(1)
	}
}
