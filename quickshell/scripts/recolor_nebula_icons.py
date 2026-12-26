#!/usr/bin/env python3
"""Recolor Nebula-Icons-purple into Nebula-Icons-accent from the current DMS color.

Faithful to Nebula's recolor_icons.py: keeps the same hue-shift logic, icon names,
index theme shape and gsettings icon-theme toggle. Reads the primary color from
DMS dms-colors.json instead of Nebula's generated colors.json.
"""
import colorsys
import json
import os
import shutil
import subprocess
import sys

HOME = os.path.expanduser("~")
XDG_STATE_HOME = os.environ.get("XDG_STATE_HOME", f"{HOME}/.local/state")
XDG_CACHE_HOME = os.environ.get("XDG_CACHE_HOME", f"{HOME}/.cache")
ICONS = f"{HOME}/.local/share/icons"
DST = f"{ICONS}/Nebula-Icons-accent"


def resolve_source(shell_dir=""):
    candidates = [f"{ICONS}/Nebula-Icons-purple"]
    if shell_dir:
        candidates.append(os.path.join(shell_dir, "assets", "icons", "Nebula-Icons-purple"))
    for path in candidates:
        if os.path.isdir(path):
            return path
    return candidates[0]
PURPLE = "#7e57c2"
# The source purple's saturation and lightness, kept so the folders keep their look
SAT, LIGHT = 0.47, 0.55
# GNOME's accent presets, by hue (slate: for colourless wallpapers)
PRESETS = [("red", 0), ("orange", 28), ("yellow", 50), ("green", 130), ("teal", 180), ("blue", 215),
           ("purple", 270), ("pink", 325), ("red", 360)]


def hex_to_hls(c):
    c = c.lstrip("#")
    r, g, b = (int(c[i:i + 2], 16) / 255 for i in (0, 2, 4))
    return colorsys.rgb_to_hls(r, g, b)


def target_colour(accent):
    h, _, s = hex_to_hls(accent)
    r, g, b = colorsys.hls_to_rgb(h, LIGHT, min(SAT, s))  # A grey accent stays grey
    return "#%02x%02x%02x" % (round(r * 255), round(g * 255), round(b * 255)), h * 360, s


def gnome_accent(hue, sat):
    if sat < 0.15:
        return "slate"
    return min(PRESETS, key=lambda p: abs(p[1] - hue))[0]


def files_with_purple():
    """Relative paths of the source icons that use the purple; found once, then remembered"""
    listing = f"{DST}/.files"
    if os.path.exists(listing):
        with open(listing) as f:
            return f.read().split("\n")
    out = []
    for root, _, names in os.walk(SRC):  # Real folders only: the @2x ones are links to them (see link_like_source)
        for n in names:
            if n.endswith(".svg"):
                p = os.path.join(root, n)
                try:
                    with open(p, errors="ignore") as f:
                        if PURPLE in f.read().lower():
                            out.append(os.path.relpath(p, SRC))
                except OSError:
                    pass
    os.makedirs(DST, exist_ok=True)
    with open(listing, "w") as f:
        f.write("\n".join(out))
    return out


def link_like_source():
    """The source's linked folders (16@2x -> 16, …) as the same links here, not copies"""
    for name in os.listdir(SRC):
        src = f"{SRC}/{name}"
        dst = f"{DST}/{name}"
        if os.path.islink(src) and not os.path.lexists(dst):
            os.symlink(os.readlink(src), dst)


def write_index():
    """The source's index.theme (same folders), renamed, inheriting it for everything not recoloured"""
    with open(f"{SRC}/index.theme") as f:
        lines = f.read().split("\n")
    out = []
    for line in lines:
        if line.startswith("Name="):
            line = "Name=Nebula Icons (accent)"
        elif line.startswith("Inherits="):
            line = "Inherits=Nebula-Icons-purple," + line[len("Inherits="):]
        out.append(line)
    if not any(l.startswith("Inherits=") for l in out):
        out.insert(out.index("[Icon Theme]") + 1, "Inherits=Nebula-Icons-purple")
    with open(f"{DST}/index.theme", "w") as f:
        f.write("\n".join(out))


def gsettings(key, value):
    subprocess.run(["gsettings", "set", "org.gnome.desktop.interface", key, value],
                   stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


def read_primary(path, mode):
    with open(path) as f:
        data = json.load(f)
    # DMS/matugen format: colors.<name>.<mode> is a hex string (or object with .color)
    colors = data.get("colors", {})
    primary = colors.get("primary", {})
    value = primary.get(mode) or primary.get("default") or primary.get("dark")
    if isinstance(value, dict):
        value = value.get("color") or value.get("hex")
    if not value:
        # Nebula simplified format fallback
        value = data.get("primary")
    if not value or not isinstance(value, str):
        raise KeyError("primary color not found")
    value = value.strip()
    if not value.startswith("#"):
        value = "#" + value
    return value


def resolve_colors_path(arg):
    if arg and os.path.isfile(arg):
        return arg
    candidates = []
    if arg:
        candidates.append(os.path.join(arg, "dms-colors.json"))
        candidates.append(arg)
    candidates.extend([
        os.path.join(XDG_CACHE_HOME, "dms", "dms-colors.json"),
        os.path.join(XDG_STATE_HOME, "dms", "dms-colors.json"),
        os.path.join(XDG_STATE_HOME, "quickshell", "user", "generated", "colors.json"),
    ])
    for path in candidates:
        if os.path.isfile(path):
            return path
    return candidates[0]


def main():
    state_dir = sys.argv[1] if len(sys.argv) > 1 else ""
    mode = sys.argv[2] if len(sys.argv) > 2 else "dark"
    shell_dir = sys.argv[3] if len(sys.argv) > 3 else ""
    src = resolve_source(shell_dir)
    if not os.path.isdir(src):
        return 0
    # Ensure the base theme is discoverable where the accent inherits it
    base_dst = f"{ICONS}/Nebula-Icons-purple"
    if os.path.realpath(src) != os.path.realpath(base_dst) and not os.path.lexists(base_dst):
        os.makedirs(ICONS, exist_ok=True)
        try:
            os.symlink(src, base_dst)
        except OSError:
            pass
    global SRC
    SRC = src
    path = resolve_colors_path(state_dir)
    try:
        accent = read_primary(path, mode)
    except (OSError, ValueError, KeyError):
        return 0
    colour, hue, sat = target_colour(accent)
    if shutil.which("gsettings"):  # Every run (also at login, where Hyprland's startup runs this)
        gsettings("accent-color", gnome_accent(hue, sat))
    stamp = f"{DST}/.colour"
    first = not os.path.exists(f"{DST}/index.theme")
    if not first and os.path.exists(stamp) and open(stamp).read() == colour:
        return 0  # Same colour as last time: the icons are already right
    for rel in files_with_purple():
        if not rel:
            continue
        src, dst = f"{SRC}/{rel}", f"{DST}/{rel}"
        try:
            with open(src, errors="ignore") as f:
                svg = f.read()
        except OSError:
            continue
        os.makedirs(os.path.dirname(dst), exist_ok=True)
        with open(dst + ".tmp", "w") as f:
            f.write(svg.replace(PURPLE, colour).replace(PURPLE.upper(), colour))
        os.replace(dst + ".tmp", dst)
    link_like_source()
    write_index()
    with open(stamp, "w") as f:
        f.write(colour)
    # Running GTK apps reload icons when the theme name changes: a quick switch away and back
    if shutil.which("gsettings"):
        gsettings("icon-theme", "Nebula-Icons-purple")
        gsettings("icon-theme", "Nebula-Icons-accent")
    return 0


if __name__ == "__main__":
    sys.exit(main())
