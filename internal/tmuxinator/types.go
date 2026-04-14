package tmuxinator

type TmuxinatorConfig struct {
	Name    string   `yaml:"name"`
	Root    string   `yaml:"root"`
	Windows []Window `yaml:"windows"`
	RawYAML string   // full file content for preview
	Path    string   // file path on disk
}

type Window struct {
	Name   string      `yaml:"-"`
	Layout string      `yaml:"layout"`
	Panes  interface{} `yaml:"panes"`
}

// ParsedPanes returns pane commands as strings.
func (w Window) ParsedPanes() []string {
	if w.Panes == nil {
		return nil
	}
	switch v := w.Panes.(type) {
	case []interface{}:
		var out []string
		for _, p := range v {
			switch pv := p.(type) {
			case string:
				out = append(out, pv)
			case map[string]interface{}:
				for _, val := range pv {
					if s, ok := val.(string); ok {
						out = append(out, s)
					}
				}
			}
		}
		return out
	}
	return nil
}
