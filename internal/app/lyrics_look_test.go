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
	"mygo-music/internal/lyrics"
)

// A paused player follows settings immediately, and changing songs doesn't
// fade the cover back in over a fixed background.
func TestLyricsBackground(t *testing.T) {
	a, main, _ := coverApp(t)
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.settings.Fog = true
	a.settings.Colors.Preset = "catppuccin"
	bump(a.themeRev)
	tt := ui.NewTester(a.settingsView, 780, 900)
	settled(tt)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		main.Frame()
	}
	pick := func(label, swatch string) {
		t.Helper()
		click("Choose " + label)
		click(swatch)
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
	}
	click("Lyrics Background")
	click("Follow Cover")
	click("Follow Theme")
	main.SetDark(true)
	main.Frame()
	bd := &a.backdropCache
	if bd.spec.top != style.Hex("#1e1e2e") || bd.spec.fog {
		t.Fatalf("theme did not replace fog: %+v", bd.spec)
	}
	a.settings.Colors.Dark.Background = "#161234"
	bump(a.themeRev)
	main.Frame()
	if bd.spec.top != style.Hex("#161234") {
		t.Fatal("theme edits did not update the open player")
	}
	click("Follow Theme")
	click("Gradient")
	pick("Start Color", "Purple")
	pick("End Color", "Black")
	pick("Highlighted Lyrics", "Indigo")
	pick("Inactive Lyrics", "Pink")
	if bd.spec.top != style.Hex("#a855f7") || bd.spec.foot != style.Hex("#000") {
		t.Fatalf("gradient: %+v", bd.spec)
	}
	for _, label := range []string{"Adjust Brightness", "Adjust Overlay Opacity"} {
		click(label)
	}
	if bd.spec.brightness == 100 || bd.spec.overlay == 0 {
		t.Fatalf("sliders did not update the canvas: %+v", bd.spec)
	}
	before := bd.spec
	a.pl.Next()
	main.Frame()
	if bd.spec != before || bd.before != nil {
		t.Fatal("changing songs disturbed the fixed gradient")
	}
	tt.Advance(time.Second)
	data, err := os.ReadFile(a.settings.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved settings
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if l := saved.LyricsLook; l.Mode != "gradient" || l.Highlight != "#6366f1" || l.Inactive != "#ec4899" {
		t.Fatalf("saved: %+v", l)
	}
	click("Gradient")
	click("Solid Color")
	pick("Solid Color", "Black")
	if bd.spec.top != bd.spec.foot || bd.spec.top != style.Hex("#000") {
		t.Fatal("solid fill didn't replace gradient")
	}
	click("Reset Lyrics Appearance")
	if a.settings.LyricsLook != defaultLyricsLook() || !bd.spec.fog {
		t.Fatal("reset did not return to the original fog")
	}
}

// A local image is decoded off the UI thread; leaving image mode rejects
// late results and a missing file leaves a usable fallback.
func TestLyricsImage(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	dir := t.TempDir()
	saveFrame(t, dir, "bg.png", coverImage(white, style.Hex("#123456")))
	path := filepath.Join(dir, "bg.png")
	old := pickWallpaper
	defer func() { pickWallpaper = old }()
	pickWallpaper = func(_ *app, got func(string)) { got(path) }
	a.settings.LyricsLook.Mode = "image"
	a.settings.LyricsLook.Blur = 12
	a.settingsPage.Set("lyrics-look")
	a.pl.Cue(framesTracks(a))
	a.nowPlaying.Set(true)
	main := ui.NewTester(a.view, 900, 600)
	settled(main)
	tt := ui.NewTester(a.settingsView, 780, 700)
	settled(tt)
	if err := tt.Click("Choose Image…"); err != nil {
		t.Fatal(err)
	}
	until(t, ch, func() bool { return a.wallpaper.bmp != nil || a.wallpaper.failed })
	main.Frame()
	if a.backdropCache.spec.image == nil || a.settings.LyricsLook.Image != path {
		t.Fatalf("the chosen image did not reach Now Playing: %+v, %+v", a.wallpaper, a.backdropCache.spec)
	}
	_ = main.Image()
	// Isolate the image callbacks from unrelated playback work.
	other := newTestApp()
	images := posts(other)
	other.loadWallpaper(path)
	other.loadWallpaper("")
	runPost(t, images)
	if other.wallpaper.bmp != nil {
		t.Fatal("a late image replaced the latest selection")
	}
	other.loadWallpaper(filepath.Join(dir, "gone.png"))
	runPost(t, images)
	if !other.wallpaper.failed || other.wallpaper.bmp != nil {
		t.Fatal("missing image was not reported")
	}
}

// With MM_FRAMES set, saves the controls and a player using theme and gradient colors.
func TestLyricsLookFrames(t *testing.T) {
	dir := framesDir(t)
	defer i18n.SetLanguage(i18n.Language())
	i18n.SetLanguage(i18n.Chinese)
	a := newTestApp()
	a.settings.Colors.Preset = "catppuccin"
	a.settings.LyricsLook.Mode = "theme"
	a.settingsPage.Set("lyrics-look")
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(lyrics.Build("[00:04.00]The sky goes green at the edges\n[00:09.00]And everyone stops to look\n[00:14.00]Nobody says a word\n[00:19.00]Nobody needs to\n[00:24.00]We stand out on the ice\n[00:29.00]Until the light goes home", ""))
	a.pl.Hold(10 * time.Second)
	a.nowPlaying.Set(true)
	a.npPane.Set(paneLyrics)
	main := ui.NewTester(a.view, 1180, 780)
	settled(main)
	saveFrame(t, dir, "lyrics-light.png", main.Image())
	main.SetDark(true)
	settled(main)
	saveFrame(t, dir, "lyrics-theme.png", main.Image())
	a.settings.LyricsLook.Mode = "gradient"
	a.settings.LyricsLook.Highlight = "#f9e2af"
	a.settings.LyricsLook.Inactive = "#cdd6f499"
	bump(a.lookRev)
	settled(main)
	saveFrame(t, dir, "lyrics-gradient.png", main.Image())
	tt := ui.NewTester(a.settingsView, 780, 640)
	tt.SetDark(true)
	settled(tt)
	saveFrame(t, dir, "lyrics-settings.png", tt.Image())
}
