#!/bin/sh
# Отладочный запуск demo-wl с проверкой целостности архива mesa.tgz.
set -eu
SYS_HOME=${AURORA_SYS_HOME:-/home}
OPT=$SYS_HOME/opt
TARBALL=${MESA_TGZ:-$HOME/mesa.tgz}
SUMFILE=${MESA_TGZ_SHA256:-$TARBALL.sha256}
[ -f "$TARBALL" ] && [ ! -L "$TARBALL" ] || { echo "нет $TARBALL" >&2; exit 1; }
[ -f "$SUMFILE" ] && [ ! -L "$SUMFILE" ] || { echo "нет $SUMFILE" >&2; exit 1; }
expected=$(awk 'NR==1{print $1}' "$SUMFILE")
printf '%s' "$expected" | grep -Eq '^[0-9a-f]{64}$' || { echo "bad sha256" >&2; exit 1; }
actual=$(sha256sum "$TARBALL" | cut -d' ' -f1)
[ "$actual" = "$expected" ] || { echo "mesa.tgz sha256 mismatch" >&2; exit 1; }
tmp=$(mktemp -d "${TMPDIR:-/tmp}/cterm-mesa.XXXXXX")
trap 'rm -rf -- "$tmp"' EXIT INT TERM
tar -xzf "$TARBALL" -C "$tmp"
[ -d "$tmp/usr/lib" ] || { echo "bad mesa archive" >&2; exit 1; }
[ ! -L "$OPT/mesa" ] || { echo "$OPT/mesa is symlink" >&2; exit 1; }
rm -rf -- "$OPT/mesa"
mkdir -p "$OPT"
mv "$tmp" "$OPT/mesa"
trap - EXIT INT TERM
for pair in "libEGL.so.1.0.0:libEGL.so.1" "libGLESv2.so.2.0.0:libGLESv2.so.2" \
    "libglapi.so.0.0.0:libglapi.so.0" "libgbm.so.1.0.0:libgbm.so.1" \
    "libdrm.so.2.4.0:libdrm.so.2"; do
    src=${pair%%:*}; dst=${pair#*:}
    [ -f "$OPT/mesa/usr/lib/$src" ] && ln -sf "$src" "$OPT/mesa/usr/lib/$dst"
done
ls "$OPT"/mesa/usr/lib/*.so.* | head -5
cd "$HOME/fyne-demo"
STATEDIR=${XDG_STATE_HOME:-$HOME/.local/state}/cterm
[ ! -L "$STATEDIR" ] || { echo "state dir is symlink" >&2; exit 1; }
mkdir -p "$STATEDIR"
[ ! -L "$STATEDIR/fyne.out" ] && [ ! -L "$STATEDIR/demo.pid" ] || { echo "output/pid symlink" >&2; exit 1; }
env XDG_RUNTIME_DIR=/run/user/100000 WAYLAND_DISPLAY=/run/display/wayland-0 \
  LD_LIBRARY_PATH="$OPT/mesa/usr/lib" \
  LIBGL_DRIVERS_PATH="$OPT/mesa/usr/lib/dri" \
  MESA_LOADER_DRIVER_OVERRIDE=swrast LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=wayland \
  GALLIUM_DRIVER=llvmpipe ./demo-wl >"$STATEDIR/fyne.out" 2>&1 &
pid=$!
echo "$pid" >"$STATEDIR/demo.pid"
sleep 12
if kill -0 "$pid" 2>/dev/null; then
    echo "pid=$pid ALIVE — окно Fyne должно быть на экране"
else
    echo "pid=$pid EXITED"
    tail -15 "$STATEDIR/fyne.out"
    exit 1
fi
