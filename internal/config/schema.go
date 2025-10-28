package config

type Layout struct {
	LeftWidth int  `yaml:"left_width"`
	RightOn   bool `yaml:"right_on"`
	Refresh   int  `yaml:"refresh"` // in ms; zero - means only manual refresh
}

type Keybindings struct {
	FocusTree   string `yaml:"focus_tree"`   // "Ctrl+b"
	FocusEditor string `yaml:"focus_editor"` // "Ctrl+e"
	ToggleRight string `yaml:"toggle_right"` // "F2"
	LeftGrow    string `yaml:"left_grow"`    // "Alt+="
	LeftShrink  string `yaml:"left_shrink"`  // "Alt+-"
}

type UI struct {
	Theme          string `yaml:"theme"`
	ShowStatus     bool   `yaml:"show_status"`
	StatusFlash    int    `yaml:"status_flash"` // in ms
	ShowHidden     bool   `yaml:"show_hidden"`
	DirectoryIcons string `yaml:"directory_icons"`
}

type GitIcons struct {
	Added    string `yaml:"added"`
	Modified string `yaml:"modified"`
}

type Git struct {
	Enabled bool     `yaml:"enabled"`
	Icons   GitIcons `yaml:"icons"`
}

type Config struct {
	Version     int         `yaml:"version"`
	UI          UI          `yaml:"ui"`
	Layout      Layout      `yaml:"layout"`
	Keybindings Keybindings `yaml:"keybindings"`
	Git         Git         `yaml:"git"`
}

// Defaults you can extend any time
func Default() *Config {
	return &Config{
		Version: 1,
		UI: UI{
			Theme:          "dark",
			ShowStatus:     true,
			StatusFlash:    1500,
			ShowHidden:     false,
			DirectoryIcons: "emoji",
		},
		Layout: Layout{
			LeftWidth: 32,
			RightOn:   false,
			Refresh:   2000,
		},
		Keybindings: Keybindings{
			FocusTree:   "Ctrl+b",
			FocusEditor: "Ctrl+e",
			ToggleRight: "F2",
			LeftGrow:    "Alt+=",
			LeftShrink:  "Alt+-",
		},
		Git: Git{
			Enabled: true,
			Icons: GitIcons{
				Added:    "[green]U[-]",
				Modified: "[yellow]M[-]",
			},
		},
	}
}
