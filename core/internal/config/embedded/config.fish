# Fish Config

## Aliases

# Package manager aliases: Fedora (dnf) or CachyOS (pacman)
if type -q dnf
    alias install="sudo dnf install"
    alias update="sudo dnf update"
    alias remove="sudo dnf remove"
    alias search="dnf search"
    alias clean="sudo dnf clean all"
    alias autoremove="sudo dnf autoremove"
else if type -q pacman
    alias install="sudo pacman -S"
    alias update="sudo pacman -Syu"
    alias remove="sudo pacman -Rns"
    alias search="pacman -Ss"
    alias clean="sudo pacman -Sc"
    alias autoremove="sudo pacman -Rns (pacman -Qtdq)"
end

# Ls Replacement
alias ls="lsd"
alias ll="lsd -l"

# fastfetch: in a terminal too narrow for the logo beside the info (116 columns: half a 1080p screen is about
# 105), a 40-column copy of the logo (ascii-narrow.txt) with less padding, so nothing wraps
function fastfetch --wraps fastfetch
    if test "$COLUMNS" -lt 116
        command fastfetch --logo ~/.config/fastfetch/ascii-narrow.txt --logo-padding-left 2 --logo-padding-right 3 $argv
    else
        command fastfetch $argv
    end
end

## Interactive shells

# No greeting (-g: set for this session, not saved into fish_variables)
set -g fish_greeting ""

if status is-interactive
    # Prompt: the user name in the theme's lavender (fish's default, bright green, is a near-white lavender
    # in this palette, too close to the host name). A palette name, so it follows the wallpaper
    set -g fish_color_user green

    # File name colours for lsd, fish completions and anything else reading LS_COLORS, as palette numbers so
    # they follow the theme: folders lavender, executables pink, links grey-lavender, broken links salmon,
    # pipes/sockets/devices light pink. Everything else stays the text colour
    set -gx LS_COLORS "di=1;32:ex=1;35:ln=36:or=31:mi=31:pi=33:so=33:bd=33:cd=33:su=1;35:sg=1;35:tw=1;32:ow=1;32"
end

## Paths

# Rust (rustup, installed with --no-modify-path so it doesn't write into conf.d)
test -d ~/.cargo/bin; and fish_add_path -g ~/.cargo/bin

# opencode
test -d ~/.opencode/bin; and fish_add_path -g ~/.opencode/bin
