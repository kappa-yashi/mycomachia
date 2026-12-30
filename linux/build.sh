#!/bin/sh
# Builds dist/mycomachia_VERSION_all.deb and dist/mycomachia-VERSION-linux.tar.gz. Run web/build.py first. Needs dpkg-deb.
set -e
version=0.1.0
cd "$(dirname "$0")/.."
page=dist/Mycomachia.html
[ -f "$page" ] || { echo "Run: python3 web/build.py"; exit 1; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

d="$work/deb"
install -Dm755 linux/mycomachia "$d/usr/bin/mycomachia"
install -Dm644 "$page" "$d/usr/share/mycomachia/Mycomachia.html"
install -Dm644 linux/mycomachia.desktop "$d/usr/share/applications/mycomachia.desktop"
install -Dm644 windows/icon.png "$d/usr/share/icons/hicolor/256x256/apps/mycomachia.png"
mkdir -p "$d/usr/share/doc/mycomachia" "$d/DEBIAN"
cat LICENSE.md ARTWORK.md THIRD-PARTY.md > "$d/usr/share/doc/mycomachia/copyright"
chmod 644 "$d/usr/share/doc/mycomachia/copyright"
cat > "$d/DEBIAN/control" <<END
Package: mycomachia
Version: $version
Architecture: all
Maintainer: kappa.yashi <kappa.yashi@pm.me>
Installed-Size: $(du -sk "$d/usr" | cut -f1)
Depends: python3, python3-gi, gir1.2-gtk-3.0, gir1.2-webkit2-4.1, gstreamer1.0-plugins-base, gstreamer1.0-plugins-good
Section: games
Priority: optional
Homepage: https://github.com/kappa-yashi/mycomachia
Description: 3D chess with mushroom pieces in a fairy tale forest
 Play the computer at three levels or a friend on the same screen, by day or
 by night. Works without internet.
END
find "$d" -type d -exec chmod 755 {} +
dpkg-deb --root-owner-group -Zxz --build "$d" "dist/mycomachia_${version}_all.deb" >/dev/null

t="$work/mycomachia"
mkdir -p "$t"
install -m755 linux/mycomachia linux/install.sh "$t/"
install -m644 "$page" linux/mycomachia.desktop LICENSE.md ARTWORK.md THIRD-PARTY.md "$t/"
install -m644 windows/icon.png "$t/mycomachia.png"
tar -C "$work" --owner=0 --group=0 -czf "dist/mycomachia-$version-linux.tar.gz" mycomachia
ls -l dist
