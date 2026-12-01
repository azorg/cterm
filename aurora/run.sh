#!/bin/sh
# Запуск Fyne-приложения на Aurora с правильным окружением.
#   ./run.sh ./app [аргументы]
set -e
HERE=$(cd "$(dirname "$0")" && pwd)
. "$HERE/env.sh"
aurora_exec_home
if [ $# -eq 0 ]; then echo "usage: $0 <binary> [args]"; exit 2; fi
export LD_LIBRARY_PATH="$AURORA_MESA${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
export LIBGL_DRIVERS_PATH="$AURORA_MESA/dri"
export MESA_LOADER_DRIVER_OVERRIDE=swrast
export LIBGL_ALWAYS_SOFTWARE=1
export GALLIUM_DRIVER=llvmpipe
export EGL_PLATFORM=wayland
exec "$@"
