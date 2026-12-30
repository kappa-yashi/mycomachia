#!/bin/sh
# Puts Mycomachia in the menu for this user only. No root needed. "./install.sh --remove" takes it out again.
set -e
here=$(cd "$(dirname "$0")" && pwd)
share="${XDG_DATA_HOME:-$HOME/.local/share}"
bin="$HOME/.local/bin"
if [ "$1" = "--remove" ]; then
    rm -f "$bin/mycomachia" "$share/mycomachia/Mycomachia.html" "$share/mycomachia/mycomachia" "$share/applications/mycomachia.desktop" "$share/icons/hicolor/256x256/apps/mycomachia.png"
    echo "Mycomachia is removed. The saved game is still in $share/mycomachia."
    exit
fi
mkdir -p "$bin" "$share/mycomachia" "$share/applications" "$share/icons/hicolor/256x256/apps"
install -m 755 "$here/mycomachia" "$share/mycomachia/mycomachia"
install -m 644 "$here/Mycomachia.html" "$share/mycomachia/"
install -m 644 "$here/mycomachia.png" "$share/icons/hicolor/256x256/apps/"
ln -sf "$share/mycomachia/mycomachia" "$bin/mycomachia"
sed "s|^Exec=.*|Exec=\"$share/mycomachia/mycomachia\"|" "$here/mycomachia.desktop" > "$share/applications/mycomachia.desktop"
echo "Mycomachia is in your menu, under Games."
