package config

type Layout struct {
    LeftWidth int  `yaml:"left_width"`
    Borders   bool `yaml:"borders"`
    RightOn   bool `yaml:"right_on"`
}

type Keybindings struct {
    FocusTree   string `yaml:"focus_tree"`   // "Ctrl+b"
    FocusEditor string `yaml:"focus_editor"` // "Ctrl+e"
    ToggleRight string `yaml:"toggle_right"` // "F2"
    LeftGrow    string `yaml:"left_grow"`    // "Alt+="
    LeftShrink  string `yaml:"left_shrink"`  // "Alt+-"
}

type UI struct {
    Theme        string `yaml:"theme"`
    ShowStatus   bool   `yaml:"show_status"`
}

type Config struct {
    Version     int         `yaml:"version"`
    UI          UI          `yaml:"ui"`
    Layout      Layout      `yaml:"layout"`
    Keybindings Keybindings `yaml:"keybindings"`
}

// Defaults you can extend any time
func Default() *Config {
    return &Config{
        Version: 1,
        UI: UI{
            Theme: "default",
            ShowStatus: true,
        },
        Layout: Layout{
            LeftWidth: 32,
            Borders:   true,
            RightOn:   true,
        },
        Keybindings: Keybindings{
            FocusTree:   "Ctrl+b",
            FocusEditor: "Ctrl+e",
            ToggleRight: "F2",
            LeftGrow:    "Alt+=",
            LeftShrink:  "Alt+-",
        },
    }
}
