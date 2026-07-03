# sbarai

TUI that turns plain-language prompts into ready-to-use [sketchybar](https://github.com/FelixKratz/SketchyBar) Lua modules (SbarLua style).

Describe a widget → sbarai generates a Lua module matching your existing config conventions → preview, refine, or edit it → install with automatic backup and reload.

## Install

```sh
./install.sh   # builds and installs to ~/.local/bin (override with SBARAI_BIN_DIR)
```

Or manually: `go build -o sbarai .`

## Usage

```sh
sbarai                       # uses ~/.config/sketchybar
sbarai -config /path/to/dir
```

Keys in preview: `s` install · `r` refine with a follow-up prompt · `e` edit in `$EDITOR` · `q` quit.

Install flow: `luac -p` syntax check → full config backup to `.sbarai-backups/<timestamp>/` → write `items/<name>.lua` → wire `require("items.<name>")` into `items/init.lua` → `sketchybar --reload`. On failure, press `R` to restore the backup.

## Backends

Picked automatically: OpenRouter if `OPENROUTER_API_KEY` is set, otherwise the `claude` CLI. Override in `~/.config/sbarai/config.toml`:

```toml
backend = "openrouter"   # or "claude-cli"
model = "anthropic/claude-sonnet-4.5"
```
