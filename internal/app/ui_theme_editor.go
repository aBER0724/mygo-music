package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type themeField struct {
	label string
	value *string
	token style.Color
}

// The well shows the listener's pick or, when unset, the color in use.
// Sidebar and tint are app colors rather than MyGo theme tokens.
func themeFields(o *colorOverrides) []themeField {
	p := style.Palette
	return []themeField{
		{T("Accent Color"), &o.Accent, p.Accent},
		{T("Page Background"), &o.Background, p.Background},
		{T("Sidebar Background"), &o.Sidebar, style.Color{}},
		{T("Control Background"), &o.Surface, p.Surface},
		{T("Primary Text"), &o.Text, p.Text},
		{T("Secondary Text"), &o.Muted, p.TextMuted},
		{T("Border"), &o.Border, p.Border},
		{T("Background Tint"), &o.Tint, style.Color{}},
		{T("Accent Button Text"), &o.AccentText, p.AccentText},
		{T("Accent Button Hover"), &o.AccentHover, p.AccentHover},
		{T("Accent Button Pressed"), &o.AccentPressed, p.AccentPressed},
		{T("Control Hover"), &o.SurfaceHover, p.SurfaceHover},
		{T("Control Pressed"), &o.SurfacePressed, p.SurfacePressed},
		{T("Text Selection"), &o.Selection, p.Selection},
		{T("Focus Ring"), &o.Focus, p.Focus},
	}
}

func colorHex(v style.Color) string {
	if v.A != 255 {
		return fmt.Sprintf("#%02x%02x%02x%02x", v.R, v.G, v.B, v.A)
	}
	return fmt.Sprintf("#%02x%02x%02x", v.R, v.G, v.B)
}

func (a *app) themeEditor() {
	c := ui.Current()
	// Rebuild only when the appearance switches, never during a drag.
	ui.DynamicOn(func() bool { return c.Theme().Dark }, func(dark bool) {
		o := a.settings.Colors.overrides(dark)
		// Save once after a drag, or immediately when the editor closes.
		var cancel func()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
				a.settings.save()
			}
		})
		changed := func() {
			bump(a.themeRev)
			if cancel != nil {
				cancel()
			}
			cancel = c.After(250*time.Millisecond, func() {
				cancel = nil
				a.settings.save()
			})
		}

		// Keep the editor and its reset buttons readable even if the listener
		// picks the same foreground and background for the rest of the app.
		base := ui.LightTheme()
		title := T("Light Colors")
		if dark {
			base, title = ui.DarkTheme(), T("Dark Colors")
		}
		// Capture the window theme outside Themed; a lazy memo first read by
		// a well would resolve its colors against the editor's neutral theme.
		current := ui.NewSignal[*ui.Theme](nil)
		ui.Watch(c.Theme, func(t, _ *ui.Theme) { current.Set(t) })
		ui.Themed(base).Style(style.Padding(12, 16), style.Gap(5)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(title).Style(style.FontSize(13), style.FontWeight(600), style.Grow(1))
				ui.Button(T("Reset All")).Disabled(func() bool {
					a.themeRev.Get()
					return *o == (colorOverrides{})
				}).OnClick(func() { *o = colorOverrides{}; changed() })
			})
			for _, field := range themeFields(o) {
				if field.value == &o.AccentText {
					ui.Text(T("Interaction Colors")).Style(style.FontSize(13), style.FontWeight(600), style.Margin(10, 0, 4, 0))
				}
				color := ui.NewSignal(style.Color{})
				ui.Watch(func() style.Color {
					a.themeRev.Get()
					if v, err := style.ParseHex(*field.value); err == nil {
						return v
					}
					switch field.value {
					case &o.Sidebar:
						return a.settings.Colors.sidebar(dark, false)
					case &o.Tint:
						return a.settings.Colors.basePalette(dark).bg
					}
					return current.Get().Resolve(field.token)
				}, func(v, _ style.Color) { color.Set(v) })
				ui.Row().Key(field.label).Style(style.Align(style.Center), style.Gap(10), style.MinHeight(33)).Children(func() {
					ui.Text(field.label).Style(style.FontSize(13), style.Grow(1), style.Shrink(1), style.MinWidth(0))
					ui.Text(func() string {
						a.themeRev.Get()
						if field.value == &o.Tint && *field.value == "" {
							return T("Off")
						}
						return strings.ToUpper(colorHex(color.Get()))
					}).Style(style.FontSize(12), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted))
					ui.ColorWell(color).Label(Tf("Choose %s", field.label)).OnChange(func() {
						*field.value = colorHex(color.Peek())
						changed()
					})
					ui.Button(T("Reset")).Label(Tf("Reset %s", field.label)).Disabled(func() bool {
						a.themeRev.Get()
						return *field.value == ""
					}).OnClick(func() { *field.value = ""; changed() })
				})
			}
		})
	})
}
