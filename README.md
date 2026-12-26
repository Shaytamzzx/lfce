# lfce — Look For Configuration Errors

A small terminal tool that checks your config file for errors
before you reload it, and tells you exactly which line is wrong
and how to fix it.

Written in Go as one static binary that runs on
any Linux distro: Arch, Debian, Fedora, RHEL, and friends.

Follow me on TikTok: [@shirayukihaytamzzx](https://www.tiktok.com/@shirayukihaytamzzx)
My Linktree: https://linktr.ee/haytamzzx
:D

## Supported formats

## lua
## json
## toml
## ini
## env/hypr
## yaml
## sshd
## systemd
## nginx


The format is detected from the file name. If lfce does not
recognize a file, it says so instead of guessing. Force a checker
with `--format`:

```bash
lfce --format hyprland my-config.conf

```
## Install

Requires Go to build from source:

    git clone https://github.com/Shaytamzzx/lfce.git
    cd lfce
    ./install.sh

The installer builds lfce and installs it to /usr/local/bin
(or ~/.local/bin when sudo is unavailable), so lfce works
from anywhere.
Or 
Download pre-built binary (no Go required)

## Usage

    lfce webview.json

Example report:

    checking config: hyprland.conf
    format: hyprland
    found 1 error(s) in hyprland.conf
    # hyprland.conf
    10# bordr_size = 2
       unknown key "bordr_size" in section "general"
       suggestion: change "bordr_size" to "border_size"

## Exit codes

- 0 — no errors found
- 1 — errors found in the config
- 2 — lfce could not check the file (unsupported format or unreadable)

That makes lfce easy to use in scripts and CI for your dotfiles.

## Status

Early but usable. Ten formats are supported today: Hyprland, Lua, YAML, sshd, systemd, nginx, JSON, TOML, INI, and .env. Where an official validator or parser exists, lfce uses it: systemd-analyze, sshd -t, and nginx -t when installed, plus the yaml.v3 and BurntSushi TOML parsers. More checkers are planned, one format at a time:
Sway/i3, kitty, and more.
Issues and pull requests are welcome.

## License

GNU General Public License v3.0. See [LICENSE](LICENSE).

Originally created by Shaytamzzx (haytamzzx).
