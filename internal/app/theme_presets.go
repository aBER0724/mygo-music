package app

import "github.com/egoist/mygo/style"

// A preset pairs an editor's light and dark workbench colors. Keep IDs
// independent of the names shown in Settings and of the order of the menu.
type themePreset struct {
	id, name string
	light    scheme
	dark     []scheme
}

type scheme struct {
	name, page, sidebar, surface, text, muted, border, accent string
}

var themePresets = []themePreset{
	{name: "MyGo Music"},
	{
		id: "github", name: "GitHub",
		light: scheme{"GitHub Light", "#ffffff", "#f6f8fa", "#f6f8fa", "#1f2328", "#59636e", "#d1d9e0", "#0969da"},
		dark: []scheme{
			{"GitHub Dark", "#0d1117", "#010409", "#212830", "#f0f6fc", "#9198a1", "#3d444d", "#4493f8"},
			{"Dark Dimmed", "#22272e", "#1c2128", "#2d333b", "#adbac7", "#909dab", "#444c56", "#539bf5"},
		},
	},
	{
		id: "catppuccin", name: "Catppuccin",
		light: scheme{"Latte", "#eff1f5", "#e6e9ef", "#ccd0da", "#4c4f69", "#6c6f85", "#bcc0cc", "#8839ef"},
		dark: []scheme{
			{"Mocha", "#1e1e2e", "#181825", "#313244", "#cdd6f4", "#a6adc8", "#45475a", "#cba6f7"},
			{"Macchiato", "#24273a", "#1e2030", "#363a4f", "#cad3f5", "#a5adcb", "#494d64", "#c6a0f6"},
			{"Frappé", "#303446", "#292c3c", "#414559", "#c6d0f5", "#a5adce", "#51576d", "#ca9ee6"},
		},
	},
	{
		id: "one", name: "One Dark Pro",
		light: scheme{"One Light", "#fafafa", "#f0f0f0", "#e5e5e6", "#383a42", "#696c77", "#d4d4d5", "#4078f2"},
		dark:  []scheme{{"One Dark Pro", "#282c34", "#21252b", "#333842", "#abb2bf", "#939baa", "#454b56", "#61afef"}},
	},
	{
		id: "tokyo-night", name: "Tokyo Night",
		light: scheme{"Day", "#e1e2e7", "#d0d5e3", "#c4c8da", "#3760bf", "#526080", "#a8aecb", "#7847bd"},
		dark: []scheme{
			{"Night", "#1a1b26", "#16161e", "#24283b", "#c0caf5", "#a9b1d6", "#414868", "#7aa2f7"},
			{"Storm", "#24283b", "#1f2335", "#292e42", "#c0caf5", "#a9b1d6", "#414868", "#bb9af7"},
		},
	},
	{
		id: "dracula", name: "Dracula",
		light: scheme{"Alucard", "#fffbeb", "#f3eedf", "#ece9df", "#1f1f1f", "#6c664b", "#cecbc1", "#644ac9"},
		dark:  []scheme{{"Dracula", "#282a36", "#21222c", "#44475a", "#f8f8f2", "#b4bcd5", "#53576e", "#bd93f9"}},
	},
	{
		id: "nord", name: "Nord",
		light: scheme{"Snow Storm", "#eceff4", "#e5e9f0", "#d8dee9", "#2e3440", "#4c566a", "#bbc5d5", "#5e81ac"},
		dark:  []scheme{{"Polar Night", "#2e3440", "#272c36", "#3b4252", "#eceff4", "#d8dee9", "#4c566a", "#88c0d0"}},
	},
	{
		id: "solarized", name: "Solarized",
		light: scheme{"Light", "#fdf6e3", "#eee8d5", "#eee8d5", "#586e75", "#657b83", "#d3cbb7", "#268bd2"},
		dark:  []scheme{{"Dark", "#002b36", "#00212b", "#073642", "#93a1a1", "#839496", "#31535b", "#2aa198"}},
	},
	{
		id: "gruvbox", name: "Gruvbox",
		light: scheme{"Light", "#fbf1c7", "#ebdbb2", "#ebdbb2", "#3c3836", "#665c54", "#d5c4a1", "#af3a03"},
		dark:  []scheme{{"Dark", "#282828", "#1d2021", "#3c3836", "#ebdbb2", "#bdae93", "#504945", "#fe8019"}},
	},
}

func (colors themeColors) presetIndex() int {
	for i := range themePresets {
		if themePresets[i].id == colors.Preset {
			return i
		}
	}
	return 0
}

func (colors themeColors) preset() *themePreset {
	return &themePresets[colors.presetIndex()]
}

func (colors themeColors) scheme(dark bool) scheme {
	p := colors.preset()
	if !dark || len(p.dark) == 0 {
		return p.light
	}
	for _, v := range p.dark {
		if v.name == colors.Variant {
			return v
		}
	}
	return p.dark[0]
}

// selectPreset puts the old adjustments aside and restores the new preset's.
func (s *settings) selectPreset(id string) {
	old := s.Colors
	if old.Preset == id {
		return
	}
	if old != (themeColors{Preset: old.Preset}) {
		if s.SavedColors == nil {
			s.SavedColors = make(map[string]themeColors)
		}
		s.SavedColors[old.Preset] = old
	}
	s.Colors = s.SavedColors[id]
	s.Colors.Preset = id
	delete(s.SavedColors, id)
}

func (colors themeColors) basePalette(dark bool) palette {
	p := lightPalette
	if dark {
		p = darkPalette
	}
	if s := colors.scheme(dark); s.page != "" {
		p.bg, p.sidebar = style.Hex(s.page), style.Hex(s.sidebar)
		p.text, p.muted = style.Hex(s.text), style.Hex(s.muted)
		p.subtle, p.hairline = style.Hex(s.surface), style.Hex(s.border)
		p.accent = style.Hex(s.accent)
	}
	return p
}
