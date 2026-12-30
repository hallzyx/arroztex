#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
base=$(mktemp -d)
trap 'rm -rf "$base"' EXIT
chmod 755 "$base"
mkdir -p "$base/DEBIAN" "$base/usr/bin" "$base/usr/share/applications" "$base/usr/share/icons/hicolor/scalable/apps" "$base/usr/share/doc/arroztex"
install -m 755 dist/arroztex "$base/usr/bin/arroztex"
install -m 644 ui/brand.svg "$base/usr/share/icons/hicolor/scalable/apps/arroztex.svg"
install -m 644 README.md AVISOS.txt "$base/usr/share/doc/arroztex/"
install -m 644 LICENSE "$base/usr/share/doc/arroztex/copyright"
cat > "$base/DEBIAN/control" <<'CONTROL'
Package: arroztex
Version: 0.4.0
Section: utils
Priority: optional
Architecture: amd64
Maintainer: ArrozTek <83524087+hallzyx@users.noreply.github.com>
Depends: libc6 (>= 2.34), libgtk-3-0t64 | libgtk-3-0, libwebkit2gtk-4.1-0, libjavascriptcoregtk-4.1-0, libsoup-3.0-0, libglib2.0-0t64 | libglib2.0-0
Description: Revisión local de privacidad para archivos y registros
 Análisis estático de archivos ZIP, texto y HAR con consultas de IA opcionales.
CONTROL
cat > "$base/usr/share/applications/arroztex.desktop" <<'DESKTOP'
[Desktop Entry]
Name=ArrozTex
Type=Application
Exec=/usr/bin/arroztex
Icon=arroztex
Terminal=false
Categories=Utility;Security;
Comment=Local privacy review by ArrozTek
Comment[es]=Revisión de privacidad de proyectos y registros
DESKTOP
dpkg-deb --root-owner-group -Zxz -z5 --build "$base" dist/ArrozTex-0.4.0-Linux-amd64.deb
