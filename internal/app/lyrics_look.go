package app

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

// An empty mode preserves the original cover backdrop, including its fog.
type lyricsLook struct {
	Mode       string `json:"mode,omitempty"`
	Solid      string `json:"solid,omitempty"`
	Start      string `json:"start,omitempty"`
	End        string `json:"end,omitempty"`
	Image      string `json:"image,omitempty"`
	Blur       int    `json:"blur"`
	Brightness int    `json:"brightness"`
	Overlay    int    `json:"overlay"`
	Highlight  string `json:"highlight,omitempty"`
	Inactive   string `json:"inactive,omitempty"`
}

func defaultLyricsLook() lyricsLook {
	return lyricsLook{Brightness: 100}
}

var lyricModes = []struct{ id, name string }{
	{"", N("Follow Cover")}, {"theme", N("Follow Theme")}, {"solid", N("Solid Color")},
	{"gradient", N("Gradient")}, {"image", N("Local Image")},
}

func (l lyricsLook) modeIndex() int {
	for i, m := range lyricModes {
		if m.id == l.Mode {
			return i
		}
	}
	return 0
}

// backdropSpec is also the canvas cache key. Fixed backgrounds deliberately
// don't refer to artwork: a track change must not restart their fade.
type backdropSpec struct {
	mode                      string
	art                       *artwork
	image                     *ui.Bitmap
	tint, top, foot           style.Color
	fog                       bool
	blur, brightness, overlay int
}

var (
	solidDefault = style.Hex("#1e1e2e")
	startDefault = style.Hex("#493969")
	endDefault   = style.Hex("#132238")
)

func (a *app) backdropSpec(t *ui.Theme, art *artwork, tint style.Color) backdropSpec {
	l := a.settings.LyricsLook
	s := backdropSpec{mode: lyricModes[l.modeIndex()].id, brightness: min(150, max(0, l.Brightness)), overlay: min(100, max(0, l.Overlay))}
	switch s.mode {
	case "theme":
		s.top = t.Resolve(style.Palette.Background)
		s.foot = a.settings.Colors.sidebar(t.Dark, false)
	case "solid":
		s.top = picked(l.Solid, solidDefault)
		s.foot = s.top
	case "gradient":
		s.top, s.foot = picked(l.Start, startDefault), picked(l.End, endDefault)
	case "image":
		s.top, s.foot = solidDefault, solidDefault
		s.image = a.wallpaper.bmp
		s.blur = min(100, max(0, l.Blur))
	default:
		s.art, s.tint, s.fog = art, tint, a.settings.Fog
		s.blur = min(100, max(0, l.Blur))
	}
	return s
}

// controlInk accounts for brightness and the overlay as well as the chosen
// colors. The original cover and fog gradients are always dark.
func (a *app) controlInk(c *ui.Context) style.Color {
	a.lookRev.Get()
	s := a.backdropSpec(c.Theme(), nil, style.Color{})
	base := style.Hex("#30303a")
	if s.mode != "" && s.mode != "image" {
		base = s.top.Mix(s.foot, 0.5).Over(style.Hex("#0b0b0d"))
	} else if s.image != nil {
		base = a.wallpaper.average
	}
	black := style.RGB(0, 0, 0)
	if s.brightness > 100 {
		base = base.Mix(white, float32(s.brightness-100)/100)
	} else {
		base = base.Mix(black, float32(100-s.brightness)/100)
	}
	if luminance(base.Mix(black, float32(s.overlay)/100)) > 0.2 {
		return style.Hex("#18181b")
	}
	return white
}

// lyricInk reads the current appearance and the two optional overrides.
// Only the lyrics use these colors, not podcast captions or transport icons.
func (a *app) lyricInk(c *ui.Context, active bool) style.Color {
	a.lookRev.Get()
	l := a.settings.LyricsLook
	ink := a.controlInk(c)
	if l.Mode == "theme" && l.Overlay < 30 && l.Brightness >= 80 && l.Brightness <= 120 {
		if active {
			ink = c.Theme().Resolve(style.Palette.Accent)
		} else {
			ink = c.Theme().Resolve(style.Palette.Text)
		}
	}
	if active {
		return picked(l.Highlight, ink)
	}
	return picked(l.Inactive, ink)
}

// lyricWallpaper keeps one bounded, decoded local picture. A result for an
// earlier selection must not replace a later one, even for the same path.
type lyricWallpaper struct {
	path       string
	generation int
	bmp        *ui.Bitmap
	average    style.Color
	failed     bool
}

func (a *app) watchWallpaper() {
	ui.Watch(func() string {
		a.lookRev.Get()
		l := a.settings.LyricsLook
		if l.Mode == "image" {
			return l.Image
		}
		return ""
	}, func(path, _ string) {
		if path != a.wallpaper.path {
			a.loadWallpaper(path)
		}
	})
}

func (a *app) loadWallpaper(path string) {
	gen := a.wallpaper.generation + 1
	a.wallpaper = lyricWallpaper{path: path, generation: gen}
	bump(a.lookRev)
	if path == "" {
		return
	}
	go func() {
		bmp, average, err := readWallpaper(path)
		a.post(func() {
			if a.wallpaper.generation != gen || a.quitting {
				return
			}
			a.wallpaper.bmp, a.wallpaper.average, a.wallpaper.failed = bmp, average, err != nil
			bump(a.lookRev)
		})
	}()
}

func readWallpaper(path string) (*ui.Bitmap, style.Color, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, style.Color{}, err
	}
	defer f.Close()
	const limit = 32 << 20
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, style.Color{}, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, style.Color{}, err
	}
	if len(data) > limit || cfg.Height <= 0 || cfg.Width <= 0 || cfg.Width > 32_000_000/cfg.Height {
		return nil, style.Color{}, fmt.Errorf("wallpaper too large")
	}
	img, err := decodeImage(data)
	if err != nil {
		return nil, style.Color{}, err
	}
	if side := max(cfg.Width, cfg.Height); side > 2560 {
		small := image.NewRGBA(image.Rect(0, 0, max(1, 2560*cfg.Width/side), max(1, 2560*cfg.Height/side)))
		draw.ApproxBiLinear.Scale(small, small.Bounds(), img, img.Bounds(), draw.Src, nil)
		img = small
	}
	var r, g, b uint32
	for y := range 16 {
		for x := range 16 {
			rr, gg, bb, _ := img.At((2*x+1)*img.Bounds().Dx()/32, (2*y+1)*img.Bounds().Dy()/32).RGBA()
			r, g, b = r+rr, g+gg, b+bb
		}
	}
	return ui.NewBitmap(img), style.RGB(uint8(r>>16), uint8(g>>16), uint8(b>>16)), nil
}

var pickWallpaper = func(a *app, got func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   T("Choose Background Image"),
			Filters: []mygo.FileFilter{{Name: T("Images"), Extensions: []string{"png", "jpg", "jpeg", "webp"}}},
		})
		if err == nil && len(paths) > 0 {
			a.post(func() { got(paths[0]) })
		}
	}()
}
