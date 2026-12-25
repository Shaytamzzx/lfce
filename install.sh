#!/bin/sh
set -eu

cat <<'EOF'
#################################################
#                                               #
#   ██╗     ███████╗ ██████╗ ███████╗           #
#   ██║     ██╔════╝██╔════╝ ██╔════╝           #
#   ██║     █████╗  ██║      █████╗             #
#   ██║     ██╔══╝  ██║      ██╔══╝             #
#   ███████╗██║     ╚██████╗ ███████╗           #
#   ╚══════╝╚═╝      ╚═════╝ ╚══════╝           #
#                                               #
#        LOOK FOR CONFIGURATION ERRORS          #
#                                               #
#################################################
follow meee on tiktok :) @shirayukihaytamzzx
my linktree! https://linktr.ee/haytamzzx
_________________________________________________
EOF

cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
    echo "error: Go is not installed."
    echo "install it first, for example:"
    echo "  Arch:          sudo pacman -S go"
    echo "  Debian/Ubuntu: sudo apt install golang"
    echo "  Fedora/RHEL:   sudo dnf install golang"
    exit 1
fi

echo "building lfce..."
go build -o lfce .

if command -v sudo >/dev/null 2>&1 && sudo install -m 755 lfce /usr/local/bin/lfce; then
    echo "installed to /usr/local/bin/lfce"
else
    mkdir -p "$HOME/.local/bin"
    install -m 755 lfce "$HOME/.local/bin/lfce"
    echo "installed to $HOME/.local/bin/lfce"
    case ":$PATH:" in
        *":$HOME/.local/bin:"*) ;;
        *) echo "warning: add $HOME/.local/bin to your PATH" ;;
    esac
fi

rm -f lfce
echo "done! try: lfce ~/hypr/hyprland.conf"
