#!/bin/sh
# Run under a dedicated Xvfb display with a clean profile, never on a user's desktop.
set -eu
test "${GITHUB_ACTIONS:-}" = true
test -n "$RUNNER_TEMP"
export HOME="$(mktemp -d "$RUNNER_TEMP/screens.XXXXXX")"
export XDG_CONFIG_HOME="$HOME/config" XDG_DATA_HOME="$HOME/data" XDG_CACHE_HOME="$HOME/cache"
export GDK_BACKEND=x11 GDK_SCALE=1 WEBKIT_DISABLE_COMPOSITING_MODE=1 LIBGL_ALWAYS_SOFTWARE=1
export LC_ALL=es_ES.UTF-8
mkdir -p screens
/usr/bin/arroztex &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
win=$(timeout 40 xdotool search --sync --onlyvisible --name '^ArrozTex$' | head -1)
test -n "$win"
xdotool windowmove "$win" 0 0 windowsize "$win" 1360 970 windowfocus "$win"
sleep 5
xdotool getwindowgeometry "$win"
click() {
  xdotool mousemove --window "$win" "$1" "$2" click 1
  sleep 0.4
}
shot() {
  kill -0 "$pid"
  xdotool mousemove 1400 990
  sleep 1
  import -silent -window root -crop 1360x970+0+0 +repage "screens/ArrozTex-1.3.0-$1.png"
}
nav() {
  # Clear focus in the title strip, then use the application's keyboard navigation.
  click 600 32
  xdotool key --delay 85 F6 Home
  n=$1
  while [ "$n" -gt 0 ]; do
    xdotool key Down
    n=$((n-1))
  done
  xdotool key Return
  sleep 0.7
}
shot Recorrido
click 600 32
xdotool key Escape
sleep 0.5
shot Inicio
click 600 32
xdotool key --delay 140 F6 F6 Tab Tab Tab Tab Tab Tab Tab Return
sleep 1
shot Resumen
nav 3
shot Senales
nav 2
xdotool key --delay 110 F6 Tab Tab Return
sleep 0.7
shot Plan
nav 4
xdotool key --delay 110 F6 Tab Tab Tab Return
shot Correcciones
nav 7
xdotool key --delay 110 F6 Tab Tab Tab Return
shot Inventario
nav 6
xdotool key --delay 110 F6 Tab Tab Return
shot Limpieza
sha256sum screens/*.png
