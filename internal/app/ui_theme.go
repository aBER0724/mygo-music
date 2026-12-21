package app

import (
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// watchTheme updates each open window without replacing its view (or closing
// the picker while the listener drags). SetThemes keeps following the system.
func (a *app) watchTheme() {
	c := ui.Current()
	ui.Watch(func() themeColors {
		a.themeRev.Get()
		return a.settings.Colors
	}, func(colors, _ themeColors) {
		c.SetThemes(colors.theme(ui.LightTheme()), colors.theme(ui.DarkTheme()))
	})
}

func (colors themeColors) theme(t *ui.Theme) *ui.Theme {
	p := colors.basePalette(t.Dark)
	o := colors.overrides(t.Dark)
	preset := colors.preset().id != ""
	if preset {
		t.Border, t.Surface = p.hairline, p.subtle
	}
	p.text = picked(o.Text, p.text)
	t.Text, t.TextMuted = p.text, picked(o.Muted, p.muted)
	t.Border = picked(o.Border, t.Border)
	if tint, err := style.ParseHex(o.Tint); err == nil {
		// Keep the page light or dark even with a saturated tint.
		p.bg = tint.Alpha(0.12).Over(p.bg)
		t.Surface = tint.Alpha(0.12).Over(t.Surface)
		t.SurfaceHover = tint.Alpha(0.12).Over(t.SurfaceHover)
		t.SurfacePressed = tint.Alpha(0.12).Over(t.SurfacePressed)
	}
	// Direct picks override the tint. Unset interaction colors follow the
	// corresponding base colors, even while the picker is open.
	p.bg = picked(o.Background, p.bg)
	t.Surface = picked(o.Surface, t.Surface)
	if preset || o.Surface != "" {
		t.SurfaceHover = t.Surface.Mix(p.text, 0.08)
		t.SurfacePressed = t.Surface.Mix(p.text, 0.16)
	}
	t.SurfaceHover = picked(o.SurfaceHover, t.SurfaceHover)
	t.SurfacePressed = picked(o.SurfacePressed, t.SurfacePressed)
	accent, err := style.ParseHex(o.Accent)
	if err == nil {
		p.accent = accent.Over(p.bg)
	}
	if err == nil || preset || o.Background != "" {
		p.accent = readableAccent(p.accent, p)
		// Above the point where black and white have equal contrast, use black.
		if luminance(p.accent) > 0.179 {
			p.onAccent = style.RGB(0, 0, 0)
		}
	}
	t.Background = p.bg
	useAccent(t, p)
	t.AccentText = picked(o.AccentText, t.AccentText)
	t.AccentHover = picked(o.AccentHover, t.AccentHover)
	t.AccentPressed = picked(o.AccentPressed, t.AccentPressed)
	t.Selection = picked(o.Selection, p.accent.Alpha(0.3))
	t.Focus = picked(o.Focus, p.accent.Alpha(0.55))
	// Keep the chosen color visible in the player while Settings has focus.
	t.InactiveAccent = style.Color{}
	return t
}

func picked(hex string, fallback style.Color) style.Color {
	if hex != "" {
		if v, err := style.ParseHex(hex); err == nil {
			return v
		}
	}
	return fallback
}

// darkAccent is for controls over artwork and the notch, which stay dark
// even when the page behind them is light.
func (a *app) darkAccent() func() style.Color {
	c := ui.Current()
	return func() style.Color {
		a.themeRev.Get()
		colors := a.settings.Colors
		if accent, err := style.ParseHex(colors.overrides(c.Theme().Dark).Accent); err == nil {
			return readableAccent(accent.Over(darkPalette.bg), darkPalette)
		}
		if colors.preset().id != "" {
			return colors.basePalette(true).accent
		}
		return a.pal.accent
	}
}

// sidebarColor leaves the desktop showing through a material sidebar.
func (a *app) sidebarColor(c *ui.Context, vibrant bool) style.Color {
	a.themeRev.Get()
	colors := a.settings.Colors
	return colors.sidebar(c.Theme().Dark, vibrant)
}

func (colors themeColors) sidebar(dark, vibrant bool) style.Color {
	o := colors.overrides(dark)
	base := colors.basePalette(dark).sidebar
	if vibrant && colors.preset().id == "" {
		base = style.Transparent
	}
	if tint, err := style.ParseHex(o.Tint); err == nil {
		base = tint.Alpha(0.18).Over(base)
	}
	return picked(o.Sidebar, base)
}

// readableAccent moves only colors too close to the page toward its text,
// stopping at 3:1 contrast for controls and selection marks.
func readableAccent(accent style.Color, p palette) style.Color {
	bg := luminance(p.bg) + 0.05
	for i := 0; i < 32; i++ {
		c := accent.Mix(p.text, float32(i)/32)
		fg := luminance(c) + 0.05
		if max(bg, fg) >= 3*min(bg, fg) {
			return c
		}
	}
	return p.text
}

// luminance is relative luminance in linear sRGB.
func luminance(c style.Color) float64 {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

// A search for a family or a variant leads to the same picker.
func themeSearchText() string {
	names := []string{T("Color Theme"), T("Dark Variant"), T("Customize"), "VS Code"}
	for _, field := range themeFields(&colorOverrides{}) {
		names = append(names, field.label)
	}
	for _, preset := range themePresets {
		names = append(names, preset.name, preset.light.name)
		for _, v := range preset.dark {
			names = append(names, v.name)
		}
	}
	return strings.Join(names, " ")
}

func (a *app) themeSettings() {
	s := &a.settings
	editing := ui.NewSignal(false)
	family := func() *themePreset {
		a.themeRev.Get()
		return s.Colors.preset()
	}
	settingsRowView(a.pal, T("Color Theme"), "", func() {
		ui.Button(func() string {
			if editing.Get() {
				return T("Done")
			}
			return T("Customize")
		}).OnClick(func() { editing.Set(!editing.Peek()) })
		labels := make([]string, len(themePresets))
		for i, p := range themePresets {
			labels[i] = p.name
		}
		choice("theme", T("Color Theme"), labels, func() int {
			a.themeRev.Get()
			return s.Colors.presetIndex()
		}, func(i int) {
			editing.Set(false)
			s.selectPreset(themePresets[i].id)
			bump(a.themeRev)
			s.save()
		})
	})
	ui.DynamicOn(family, func(p *themePreset) {
		if len(p.dark) < 2 {
			return
		}
		labels := make([]string, len(p.dark))
		for i, v := range p.dark {
			labels[i] = v.name
		}
		settingsRowView(a.pal, T("Dark Variant"), Tf("Light: %s", p.light.name), func() {
			choice("variant", T("Dark Variant"), labels, func() int {
				a.themeRev.Get()
				for i, v := range p.dark {
					if v.name == s.Colors.Variant {
						return i
					}
				}
				return 0
			}, func(i int) {
				s.Colors.Variant = p.dark[i].name
				bump(a.themeRev)
				s.save()
			})
		})
	})
	ui.Show(editing, a.themeEditor)
}
