package tmux

import "time"

type Session struct {
	Name      string
	Windows   int
	Attached  bool
	Created   time.Time
	HasConfig bool // true if a matching tmuxinator config exists
}

type Window struct {
	Index  int
	Name   string
	Active bool
	Panes  int
	Layout string
}

type Pane struct {
	Index   int
	Command string
	Active  bool
	CWD     string
}
