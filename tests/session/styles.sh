# A scene for tests/session/run.sh of the repository desktop: from one desktop of Hale to the next on a running Plasma, and all the
# ways back. It looks at the panels and at the files. See README.md for how to run it. `ada` needs the dock of the repository desktop.
design() { "$(command -v hale-design || echo /usr/libexec/test/hale-design)" "$@"; }
does() { local log; log=/logs/$(tr -c 'a-z\n' - <<< "$*").json; design "$@" > "$log" 2>&1; grep -q '"ok": *true' "$log" || { echo "note $*: $(tr -d '\n' < "$log" | head -c 300)"; return 1; }; }
# Every panel as "strip left 244", the dock without its size, which follows from what stands in it.
panels_now() { script 'print(panels().map(p => { const kind = p.type.split(".").pop(); return kind + " " + p.location + (kind === "dock" ? "" : " " + Math.round(p.height)); }).sort().join(", "))' | sed "s/^('//; s/\\\\n.*//; s/',)$//"; }
is() { [[ $(panels_now) == "$1" ]]; }
are() { until_ 15 is "$1" || { echo "note panels: $(panels_now)"; return 1; }; }
# The number of a widget stays as long as the widget does.
widgets_now() { script 'print(panels().filter(p => p.type === "org.halelinux.strip").map(p => p.id + ":" + p.widgets().map(w => w.id + w.type).sort().join()).join())'; }
whole() { [[ $(widgets_now) == "$widgets" ]] || { echo "note widgets: $(widgets_now), before: $widgets"; return 1; }; }
decoration() { kreadconfig6 --file kwinrc --group org.kde.kdecoration2 --key "$1"; }
told() { # STYLE RADIUS BUTTONS: what the others read
    local bad=0 is
    is=$(kreadconfig6 --file halerc --group Look --key Style); [[ $is == "$1" ]] || { echo "note halerc: $is"; bad=1; }
    is=$(kreadconfig6 --file kwinrc --group HaleFrame --key Shape)/$(kreadconfig6 --file kwinrc --group HaleFrame --key Radius); [[ $is == "$1/$2" ]] || { echo "note frame: $is"; bad=1; }
    is=$(decoration library); [[ $is == org.halelinux.frame ]] || { echo "note decoration: $is"; bad=1; }
    is=$(decoration ButtonsOnLeft)/$(decoration ButtonsOnRight); [[ $is == "$3" ]] || { echo "note buttons: $is"; bad=1; }
    grep -q "\"style\": *\"$1\"" ~/.config/hale/look.json || { echo "note look.json is not of $1"; bad=1; }
    return $bad
}
folder=$(xdg-user-dir DESKTOP)
links() { [[ -e $folder/hale-computer.desktop && -e $folder/hale-trash.desktop ]]; }
no_links() { [[ ! -e $folder/hale-computer.desktop && ! -e $folder/hale-trash.desktop ]]; }
nothing_left() { [[ ! -e ~/.config/halerc && -z $(kreadconfig6 --file kwinrc --group HaleFrame --key Shape) && ! -e ~/.config/hale/look.json && $(decoration library) == "$library" ]]; }

sleep 3
until_ 20 grep -q systemtray <(widgets_now) # Plasma answers late while it starts
widgets=$(widgets_now) library=$(decoration library)
echo "note at first: $(panels_now), decoration ${library:-none}"
wide=244; ((W < 1400 * ${SCALE%.*})) && wide=76
first="strip bottom 56" tan="strip left $wide" ada="dock bottom, strip top 40" pano="strip bottom 52"
check "the first desktop has one strip" are "$first"

check "tan is tried" does try tan
check "its strip is on the left, $wide wide" are "$tan"
check "no widget is lost" whole
check "everybody is told of tan" told tan 22 M/IAX
sleep 3; shot tan
check "then ada is tried" does try ada
check "its bar is at the top and a dock at the bottom" are "$ada"
check "no widget is lost" whole
check "everybody is told of ada" told ada 24 XIA/M
sleep 3; shot ada
check "back" does back
check "leads to what was there before the first one" are "$first"
check "with every widget" whole
check "and leaves nothing behind" nothing_left

check "tan is loaded" does load tan
check "tan stands" are "$tan"
check "ada is loaded" does load ada
check "ada stands" are "$ada"
check "pano is loaded" does load pano
check "pano has a bar at the bottom and no dock" are "$pano"
check "no widget is lost" whole
check "everybody is told of pano" told pano 11 M/IAX
check "links to the computer and the trash are on the desktop" links
sleep 3; shot pano
check "undo" does undo
check "brings ada back with its dock" are "$ada"
check "and takes the links away" no_links
check "undo of an older change" does undo "$(sed -n 's/.*"id": *"\([^"]*\)".*/\1/p' /logs/load-ada.json)"
check "brings back what was there before it" are "$tan"
check "refresh" does refresh
check "changes nothing" are "$tan"
check "the first desktop is loaded" does load ufuk
check "and is as before" are "$first"
check "with every widget" whole
check "and leaves nothing behind" nothing_left
shot line
cp -r ~/.config/kwinrc ~/.config/kdedefaults /logs/ 2>/dev/null
true
