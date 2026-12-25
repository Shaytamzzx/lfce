# lfce — Look For Configuration Errors

A small terminal tool that checks your config file for errors
before you reload it. Built for Hyprland configs, written in Go.

follow meee on tiktok :) @shirayukihaytamzzx
my linktree! https://linktr.ee/haytamzzx

## Install

Requires Go.

    git clone https://github.com/SHaytamzzx/lfce.git
    cd lfce
    ./install.sh

## Usage

    lfce ~/hypr/hyprland.conf

Example output:

    checking config: tes.conf
    found 2 error(s) in tes.conf
    # tes.conf
    3# bordr_size = 2
       unknown key "bordr_size" in section "general"
       suggestion: change "bordr_size" to "border_size"
    4# baris ini rusak
       line is not in key = value format

Exit code is 0 when the config is clean, 1 when errors are found,
so it works in scripts and CI.

## Status

Early version. The known-keys list currently covers a few
`general` section keys and will grow.

## License

GPL-3.0. lfce is free software: you can use, modify, and
redistribute it, but derivative works must remain open source
under the same license.
Originally created by SHaytamzzx (haytamzzx).
