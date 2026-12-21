package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) pendingLyricInk(c *ui.Context, alpha float32) style.Color {
	ink := a.lyricInk(c, false)
	if a.settings.LyricsLook.Inactive != "" {
		return ink
	}
	return ink.Alpha(alpha)
}

func (a *app) lyricsLookSettings(row settingsRow, block settingsBlock) {
	l := &a.settings.LyricsLook
	mode := func() int { a.lookRev.Get(); return l.modeIndex() }
	labels := make([]string, len(lyricModes))
	for i, m := range lyricModes {
		labels[i] = m.name
	}
	keywords := []string{T("Background Source"), T("Start Color"), T("End Color"), T("Blur"), T("Choose Background Image")}
	for _, label := range labels {
		keywords = append(keywords, T(label))
	}
	block(strings.Join(keywords, " "), func() {
		settingsRowView(a.pal, T("Background Source"), T("Applies to the whole Now Playing view"), func() {
			choice("background-source", T("Background Source"), labels, mode, func(i int) {
				l.Mode = lyricModes[i].id
				bump(a.lookRev)
				a.settings.save()
			})
		})
		ui.DynamicOn(mode, func(i int) {
			color := func(label string, dst *string, fallback style.Color) {
				settingsRowView(a.pal, label, "", func() { a.lyricColor(label, dst, func() style.Color { return fallback }) })
			}
			switch lyricModes[i].id {
			case "solid":
				color(T("Solid Color"), &l.Solid, solidDefault)
			case "gradient":
				color(T("Start Color"), &l.Start, startDefault)
				color(T("End Color"), &l.End, endDefault)
			case "image":
				ui.Row().Style(style.Padding(12, 16), style.Align(style.Center), style.Gap(10)).Children(func() {
					ui.Text(func() string {
						a.lookRev.Get()
						if l.Image == "" {
							return T("Choose a PNG, JPEG or WebP image")
						}
						if a.wallpaper.failed {
							return T("Can't open this image. Choose another.")
						}
						return filepath.Base(l.Image)
					}).Style(style.FontSize(13), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true))
					ui.Button(T("Choose Image…")).OnClick(func() {
						pickWallpaper(a, func(path string) {
							if l.Mode != "image" {
								return
							}
							l.Image = path
							a.loadWallpaper(path)
							a.settings.save()
						})
					})
				})
			}
			if i == 0 || l.Mode == "image" {
				settingsRowView(a.pal, T("Blur"), "", func() { a.lyricSlider(T("Blur"), &l.Blur, 100) })
			}
		})
	})
	row(T("Brightness"), "", func() { a.lyricSlider(T("Brightness"), &l.Brightness, 150) })
	row(T("Overlay Opacity"), T("Add a black overlay to improve contrast"), func() { a.lyricSlider(T("Overlay Opacity"), &l.Overlay, 100) })
	row(T("Highlighted Lyrics"), "", func() {
		c := ui.Current()
		a.lyricColor(T("Highlighted Lyrics"), &l.Highlight, func() style.Color { return a.lyricInk(c, true) })
	})
	row(T("Inactive Lyrics"), "", func() {
		c := ui.Current()
		a.lyricColor(T("Inactive Lyrics"), &l.Inactive, func() style.Color { return a.pendingLyricInk(c, 0.28) })
	})
	row(T("Reset Lyrics Appearance"), "", func() {
		ui.Button(T("Reset All")).Label(T("Reset Lyrics Appearance")).OnClick(func() {
			*l = defaultLyricsLook()
			bump(a.lookRev)
			a.settings.save()
		})
	})
}

// Dragging updates the player immediately without saving every pointer event
// or invalidating all the other playback settings.
func (a *app) lyricEdit() func() {
	c := ui.Current()
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
			a.settings.save()
		}
	})
	return func() {
		bump(a.lookRev)
		if cancel != nil {
			cancel()
		}
		cancel = c.After(250*time.Millisecond, func() { cancel = nil; a.settings.save() })
	}
}

func (a *app) lyricSlider(label string, dst *int, limit int) {
	v := ui.NewSignal(float64(*dst))
	changed := a.lyricEdit()
	ui.Watch(func() int { a.lookRev.Get(); return *dst }, func(n, _ int) { v.Set(float64(n)) })
	ui.Row().Key(label).Style(style.Align(style.Center), style.Gap(8)).Children(func() {
		ui.StepSlider(v, 0, float64(limit), 1).Label(Tf("Adjust %s", label)).Style(style.Width(124)).OnChange(func() { *dst = int(v.Peek()); changed() })
		ui.Text(func() string { return fmt.Sprintf("%d%%", int(v.Get())) }).Style(style.Width(40), style.FontSize(12), style.TextAlign(style.End), style.TextColor(a.pal.muted))
	})
}

func (a *app) lyricColor(label string, dst *string, fallback func() style.Color) {
	v := ui.NewSignal(style.Color{})
	changed := a.lyricEdit()
	ui.Watch(func() style.Color {
		a.lookRev.Get()
		return picked(*dst, fallback())
	}, func(col, _ style.Color) { v.Set(col) })
	ui.Row().Key(label).Style(style.Align(style.Center), style.Gap(10)).Children(func() {
		ui.Text(func() string { return strings.ToUpper(colorHex(v.Get())) }).Style(style.FontSize(12), style.TextColor(a.pal.muted))
		ui.ColorWell(v).Label(Tf("Choose %s", label)).OnChange(func() { *dst = colorHex(v.Peek()); changed() })
		ui.Button(T("Reset")).Label(Tf("Reset %s", label)).Disabled(func() bool { a.lookRev.Get(); return *dst == "" }).OnClick(func() { *dst = ""; changed() })
	})
}
