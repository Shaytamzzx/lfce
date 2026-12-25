# lfce — Look For Configuration Errors

A small terminal tool that checks your config file for errors
before you reload it, and tells you exactly which line is wrong
and how to fix it.

Written in Go, zero dependencies, one static binary that runs on
any Linux distro: Arch, Debian, Fedora, RHEL, and friends.

Follow me on TikTok: [@shirayukihaytamzzx](https://www.tiktok.com/@shirayukihaytamzzx)
My Linktree: https://linktr.ee/haytamzzx

## Supported formats

| Format | Detected from | What it catches |
| --- | --- | --- |
| Hyprland | `hyprland.conf`, `~/.config/hypr/` | unknown sections/keys/keywords with spelling suggestions, malformed lines |
| JSON | `.json`, `.jsonc` | syntax errors with line/column, duplicate keys, trailing data |
| TOML | `.toml` | duplicate keys/tables, unquoted strings, invalid booleans and values |
| INI | `.ini` | duplicate keys/sections, malformed lines and section headers |
| .env | `.env` | duplicate variables, illegal names, unquoted values with spaces |

The format is detected from the file name. If lfce does not
recognize a file, it says so instead of guessing. Force a checker
with `--format`:

```bash
lfce --format hyprland my-config.conf
