package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/i18n"
)

// Picking colors updates the open player, saves the choices, and lets the
// listener reset either one without losing the other.
func TestChooseThemeColors(t *testing.T) {
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	var player *ui.Context
	main := ui.NewTester(func() {
		player = ui.Current()
		a.view()
	}, 1180, 780)
	settled(main)
	tt := ui.NewTester(a.settingsView, 780, 1450)
	settled(tt)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("Customize")
	click("Choose Accent Color")
	click("Black")
	main.Frame()
	if player.Theme().Resolve(a.pal.accent) != style.Hex("#000") {
		t.Fatal("black should stay black on a white page")
	}
	click("Indigo")
	main.Frame()
	if got := player.Theme().Resolve(a.pal.accent); got != style.Hex("#6366f1") {
		t.Fatalf("player accent while picking = %v", got)
	}
	tt.Key(0, ui.KeyEscape)
	click("Choose Background Tint")
	click("Purple")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	main.Frame()
	if got := player.Theme().Resolve(a.pal.bg); got == lightPalette.bg || got.B <= got.G {
		t.Fatalf("player background = %v", got)
	}
	saved := func() themeColors {
		t.Helper()
		b, err := os.ReadFile(a.settings.path)
		if err != nil {
			t.Fatal(err)
		}
		var s settings
		if err := json.Unmarshal(b, &s); err != nil {
			t.Fatal(err)
		}
		return s.Colors
	}
	if got := saved(); got != (themeColors{Light: colorOverrides{Accent: "#6366f1", Tint: "#a855f7"}}) {
		t.Fatalf("saved colors = %+v", got)
	}
	main.SetDark(true)
	main.Frame()
	if got := player.Theme().Resolve(a.pal.bg); got != darkPalette.bg {
		t.Fatalf("light tint leaked into dark mode: %v", got)
	}
	main.SetDark(false)
	click("Reset Accent Color")
	main.Frame()
	if player.Theme().Resolve(a.pal.accent) != lightPalette.accent || a.settings.Colors.Light.Tint == "" {
		t.Fatal("resetting the accent did not restore just the light accent")
	}
	click("Reset Background Tint")
	tt.Advance(time.Second)
	main.Frame()
	if saved() != (themeColors{}) || player.Theme().Resolve(a.pal.bg) != lightPalette.bg {
		t.Fatal("reset colors did not persist or reach the player")
	}
}

// The preset follows system appearance, remembers its dark variant across
// restarts, and doesn't overwrite the listener's previous custom colors.
func TestChooseThemePreset(t *testing.T) {
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	custom := themeColors{Dark: colorOverrides{Accent: "#227766", Tint: "#af56cd"}}
	a.settings.Colors = custom
	var player *ui.Context
	main := ui.NewTester(func() {
		player = ui.Current()
		a.view()
	}, 1180, 780)
	settled(main)
	tt := ui.NewTester(a.settingsView, 780, 640)
	settled(tt)
	choose := func(from, to string) {
		t.Helper()
		for _, label := range []string{from, to} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
		}
		main.Frame()
	}
	choose("MyGo Music", "Catppuccin")
	if th := player.Theme(); th.Resolve(a.pal.bg) != style.Hex("#eff1f5") || th.Resolve(a.pal.text) != style.Hex("#4c4f69") {
		t.Fatal("switching to Latte kept the old page or text colors")
	}
	main.SetDark(true)
	main.Frame()
	if player.Theme().Resolve(a.pal.accent) != style.Hex("#cba6f7") {
		t.Fatal("system dark mode didn't switch to Mocha")
	}
	choose("Mocha", "Frappé")
	if player.Theme().Background != style.Hex("#303446") {
		t.Fatal("dark player did not follow the variant")
	}
	choose("Catppuccin", "GitHub")
	if player.Theme().Background != style.Hex("#0d1117") {
		t.Fatal("the GitHub palette did not replace Frappé")
	}
	b, err := os.ReadFile(a.settings.path)
	if err != nil {
		t.Fatal(err)
	}
	var restored settings
	if err := json.Unmarshal(b, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Colors.Preset != "github" {
		t.Fatal("the selected preset did not persist")
	}
	restored.selectPreset("catppuccin")
	if restored.Colors.scheme(true).name != "Frappé" {
		t.Fatal("the saved dark variant was lost")
	}
	choose("GitHub Dark", "Dark Dimmed")
	if player.Theme().Background != style.Hex("#22272e") {
		t.Fatal("GitHub Dark Dimmed did not apply")
	}
	choose("GitHub", "MyGo Music")
	if a.settings.Colors != custom || player.Theme().Accent != style.Hex(custom.Dark.Accent) {
		t.Fatal("returning to the original theme didn't restore its custom colors")
	}
}

// The editor used to show its own neutral colors instead of the active
// preset; resetting a field must restore the preset in the well and player.
func TestCustomizePreset(t *testing.T) {
	a := newTestApp()
	a.settings.Colors = themeColors{Preset: "catppuccin"}
	var window *ui.Context
	tt := ui.NewTester(func() {
		window = ui.Current()
		a.settingsView()
	}, 780, 1450)
	settled(tt)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	pick := func(label, swatch string) {
		t.Helper()
		click("Choose " + label)
		click(swatch)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
	click("Customize")
	pick("Sidebar Background", "Purple")
	pick("Control Hover", "Indigo")
	if a.settings.Colors.sidebar(false, true) != style.Hex("#a855f7") || window.Theme().SurfaceHover != style.Hex("#6366f1") {
		t.Fatal("the sidebar and hover picks did not reach the theme")
	}
	tt.SetDark(true)
	settled(tt)
	pick("Page Background", "Black")
	pick("Primary Text", "Green")
	if window.Theme().Background != style.Hex("#000") || window.Theme().Text != style.Hex("#22c55e") {
		t.Fatal("editing the dark preset didn't update the page and text")
	}
	click("Reset Page Background")
	if window.Theme().Background != style.Hex("#1e1e2e") || a.settings.Colors.Dark.Text == "" {
		t.Fatal("resetting a single color did not restore just the Mocha background")
	}
	if _, ok := tt.Find("#1E1E2E"); !ok {
		t.Fatal("the reset swatch did not follow the Mocha background")
	}
	click("Reset All")
	if a.settings.Colors.Dark != (colorOverrides{}) || a.settings.Colors.Light.Sidebar != "#a855f7" {
		t.Fatal("resetting dark colors should leave light colors alone")
	}
	click("Done")
	if _, ok := tt.Find("Choose Sidebar Background"); ok {
		t.Fatal("color controls remained active after closing the editor")
	}
}

// Upgrading from shared colors keeps both appearances and saved presets.
func TestSharedThemeColors(t *testing.T) {
	var s settings
	if err := json.Unmarshal([]byte(`{"colors":{"preset":"github","variant":"Dark Dimmed","accent":"#663399"},"savedColors":{"catppuccin":{"tint":"#ffeedd"}}}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Colors.Light.Accent != "#663399" || s.Colors.Dark.Accent != "#663399" || s.Colors.Variant != "Dark Dimmed" {
		t.Fatalf("could not restore old theme: %+v", s.Colors)
	}
	s.selectPreset("catppuccin")
	if s.Colors.Light.Tint != "#ffeedd" || s.Colors.Dark.Tint != "#ffeedd" {
		t.Fatal("could not restore the old preset's tint")
	}
}

// Even nearly invisible picks leave controls and their labels legible.
func TestThemeContrast(t *testing.T) {
	for _, accent := range []string{"#fff", "#000", "#ffff00", "#0000ff00", "#11998880"} {
		for _, base := range []*ui.Theme{ui.LightTheme(), ui.DarkTheme()} {
			pick := colorOverrides{Accent: accent, Tint: "#7242ac"}
			th := themeColors{Light: pick, Dark: pick}.theme(base)
			bg, fg, text := luminance(th.Background)+0.05, luminance(th.Accent)+0.05, luminance(th.AccentText)+0.05
			if max(bg, fg)/min(bg, fg) < 3 || max(text, fg)/min(text, fg) < 4.5 {
				t.Errorf("low contrast for %s, dark=%t: %v on %v over %v", accent, th.Dark, th.AccentText, th.Accent, th.Background)
			}
		}
	}
}

// With MM_FRAMES set, saves the theme controls and the picker in use.
func TestThemeSettingsFrame(t *testing.T) {
	dir := framesDir(t)
	defer i18n.SetLanguage(i18n.Language())
	i18n.SetLanguage(i18n.Chinese)
	a := newTestApp()
	a.settings.Colors = themeColors{Dark: colorOverrides{Accent: "#6366f1", Tint: "#a855f7"}}
	tt := ui.NewTester(a.settingsView, 780, 640)
	settled(tt)
	saveFrame(t, dir, "theme.png", tt.Image())
	tt.SetDark(true)
	if err := tt.Click(T("Customize")); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	saveFrame(t, dir, "theme-editor.png", tt.Image())
	if err := tt.Click(Tf("Choose %s", T("Accent Color"))); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	saveFrame(t, dir, "theme-picker.png", tt.Image())
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click(T("Done")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	selected := "MyGo Music"
	for _, name := range []string{"Catppuccin", "GitHub"} {
		for _, label := range []string{selected, name} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
		}
		selected = name
		settled(tt)
		if name == "Catppuccin" {
			full := ui.NewTester(a.settingsView, 780, 1070)
			full.SetDark(true)
			settled(full)
			if err := full.Click(T("Customize")); err != nil {
				t.Fatal(err)
			}
			settled(full)
			saveFrame(t, dir, "theme-custom.png", full.Image())
		}
		saveFrame(t, dir, "theme-"+name+".png", tt.Image())
		tt.SetDark(false)
		settled(tt)
		saveFrame(t, dir, "theme-"+name+"-light.png", tt.Image())
		tt.SetDark(true)
		tt.Frame()
	}
}
