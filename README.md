# lazytmux

A terminal UI for managing tmux sessions and tmuxinator configs. Inspired by lazygit and lazydocker.

```
┌─ Sessions ──────────┬─ Preview ──────────────────────────────┐
│                      │                                        │
│ > rubus    (3w)      │  session: rubus                        │
│   api      (1w)      │  windows: 3                            │
│   dotfiles (1w)      │  attached: yes                         │
│                      │  tmuxinator: config found              │
├─ Configs ────────────│                                        │
│                      │  ────────────────────────────────────  │
│   rubus              │  active pane output  (scroll ↑↓)       │
│   api                │  ────────────────────────────────────  │
│   dotfiles           │                                        │
│                      │  $ npm run dev                         │
│                      │  > listening on :3000                  │
├─ Keybindings ────────┴────────────────────────────────────────┤
│ tab  r:run  enter:attach  g:goto  s:stop  e:edit  ?:help  q   │
└───────────────────────────────────────────────────────────────┘
```

## Requirements

- [tmux](https://github.com/tmux/tmux)
- [tmuxinator](https://github.com/tmuxinator/tmuxinator) *(optional — works with plain tmux too)*
- Go 1.21+

## Install

**Homebrew (macOS):**
```sh
brew install go  # if you don't have Go
git clone https://github.com/jonathangulliksen/lazytmux
cd lazytmux
go build -o lazytmux .
cp lazytmux /usr/local/bin/
```

**On macOS you may need to sign the binary** to prevent Gatekeeper from blocking it:
```sh
codesign --sign - /usr/local/bin/lazytmux
```

**Or run directly from the project directory:**
```sh
./lazytmux
```

## Usage

Just run it from anywhere:
```sh
lazytmux
```

lazytmux auto-detects whether you have tmuxinator installed. If you don't, it still works — it manages plain tmux sessions.

Tmuxinator configs are read from `~/.config/tmuxinator/` (or `~/.tmuxinator/` for older installs, or whatever `$TMUXINATOR_CONFIG` points to).

## Keybindings

| Key | Action |
|-----|--------|
| `tab` | Switch between Sessions and Configs panels |
| `j` / `↓` / scroll | Move down |
| `k` / `↑` / scroll | Move up |
| `r` | Run a tmuxinator config (starts the session) |
| `enter` | Attach to a running session |
| `g` | Jump to the matching session (from configs) or config (from sessions) |
| `s` | Stop session via tmuxinator / kill tmux session |
| `d` | Delete a tmuxinator config file |
| `e` | Edit the config in `$EDITOR` |
| `n` | Create a new tmuxinator config |
| `/` | Filter / search |
| `pgup` / `ctrl+u` | Scroll preview up |
| `pgdn` / `ctrl+d` | Scroll preview down |
| `?` | Toggle keybinding help |
| `q` / `ctrl+c` | Quit |

**Mouse support:** click to select, scroll wheel to cycle through items or scroll the preview.

## Panels

**Sessions** — all active tmux sessions. Shows window count, whether you're currently attached, and whether a tmuxinator config exists for it.

**Configs** — all tmuxinator configs from your config directory. Shows a `running` badge when there's an active session with a matching name.

**Preview** — when a session is selected, shows session info + the last 200 lines of output from the active pane (scrollable). When a config is selected, shows the parsed YAML layout.

## Tmuxinator config format

lazytmux reads standard tmuxinator YAML files:

```yaml
name: my-project
root: ~/code/my-project

windows:
  - editor:
      layout: main-vertical
      panes:
        - nvim .
        - git status
  - server:
      panes:
        - npm run dev
  - logs:
      panes:
        - tail -f logs/dev.log
```

Press `n` in lazytmux to create a new config (opens a starter file in `$EDITOR`), or `e` to edit an existing one.

## Works with tmux only

If you don't use tmuxinator, lazytmux still shows all your tmux sessions with live pane output in the preview. The `r` key and config-related features (`e`, `d`, `n`) won't be available, but session browsing and attachment work fully.
# lazytmux
