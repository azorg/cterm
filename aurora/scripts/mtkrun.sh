#!/bin/bash
# usage: mtkrun.sh <mtk-client-args...>
# Starts the pty bridge (which performs the MTK handshake and holds the preloader session),
# waits for a successful handshake, then runs mtkclient through /tmp/ttyMTK.
set -eu
SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/cterm-mtk.XXXXXX")
[ -n "$WORK" ] && [ -d "$WORK" ] || { echo "mktemp -d failed" >&2; exit 1; }
chmod 700 "$WORK"
cleanup() {
    if [ -n "${BR:-}" ] && [ -f "$BR" ]; then
        kill "$(cat "$BR")" 2>/dev/null || true
    fi
    [ -n "${WORK:-}" ] && rm -rf -- "$WORK"
}
trap cleanup EXIT INT TERM
BR=$WORK/bridge.pid
LOG=$WORK/bridge.log
export CTERM_MTK_TMPDIR="$WORK"

[ -f "$BR" ] && kill "$(cat "$BR")" 2>/dev/null
sleep 0.5
setsid nohup python3 "$SCRIPT_DIR/mtk_bridge7.py" 3600 </dev/null >/dev/null 2>&1 &
echo $! > "$BR"
echo "[*] bridge started (pid $(cat $BR)), waiting for handshake..."
for i in $(seq 1 1800); do
    if grep -q "BRIDGE HS OK" "$LOG" 2>/dev/null; then
        echo "[*] handshake OK after $((i/10))s"
        break
    fi
    sleep 0.1
done
if ! grep -q "BRIDGE HS OK" "$LOG" 2>/dev/null; then
    echo "[!] no handshake in 180s; last log lines:"
    tail -5 "$LOG"
    exit 1
fi

MTKCLIENT=${MTKCLIENT:-$HOME/mtkclient-main}
cd "$MTKCLIENT" || exit 1
echo "[*] running: python3 mtk.py $* --serialport $WORK/ttyMTK"
timeout 900 python3 mtk.py "$@" --serialport "$WORK/ttyMTK"
rc=$?
echo "[*] mtk exit=$rc"
exit $rc
