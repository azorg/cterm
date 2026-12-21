# Общие переменные окружения для сборки Go+Fyne приложений на Aurora.
# Использование:  . ./env.sh           (из каталога aurora/)
#                 AURORA_GO=/path . ./env.sh

# --- корень стенда -----------------------------------------------------------
# SYS_HOME — корень каталога /home на устройстве (переопределяется для тестов).
AURORA_SYS_HOME="${AURORA_SYS_HOME:-/home}"
AURORA_ROOT="${AURORA_ROOT:-$AURORA_SYS_HOME/opt}"
AURORA_FYNE_ROOT="${AURORA_FYNE_ROOT:-$HOME/work/cterm/aurora}"

# --- Go ----------------------------------------------------------------------
# На стенде NS220 тулчейн лежит в <home>/opt/go127 (каталога <home>/opt/go нет:
# переменная AURORA_GO позволяет указать другой путь).
if [ -n "${AURORA_GO:-}" ]; then
    GO_BIN="$AURORA_GO"
elif [ -x "$AURORA_ROOT/go127/bin/go" ]; then
    GO_BIN="$AURORA_ROOT/go127/bin"
else
    GO_BIN="$AURORA_ROOT/go/bin"
fi
export PATH="$GO_BIN:$PATH"
# Кеши стенда 1.27: <home>/opt/{gopath127,gocache127} (старые gopath/gocache
# остались от Go 1.22 и не содержат модулей Fyne 2.8).
if [ -d "$AURORA_ROOT/gopath127" ] && [ -z "${GOPATH:-}" ]; then
    export GOPATH="$AURORA_ROOT/gopath127"
else
    export GOPATH="${GOPATH:-$AURORA_ROOT/gopath}"
fi
export GOMODCACHE="${GOMODCACHE:-$GOPATH/pkg/mod}"
if [ -d "$AURORA_ROOT/gocache127" ] && [ -z "${GOCACHE:-}" ]; then
    export GOCACHE="$AURORA_ROOT/gocache127"
else
    export GOCACHE="${GOCACHE:-$AURORA_ROOT/gocache}"
fi

# --- патченный GLFW (go mod replace) ----------------------------------------
# Fyne 2.8 использует github.com/go-gl/glfw/v3.4; апстримный модуль требует
# wayland-client новее, чем в Aurora 4.0 (WL_MARSHAL_FLAG_DESTROY), поэтому
# берём патченный модуль стенда go-glfw34. go-glfw (v3.3) оставлен для
# старых Fyne.
export AURORA_GLFW="${AURORA_GLFW:-$AURORA_ROOT/aurora-fyne/go-glfw}"
export AURORA_GLFW34="${AURORA_GLFW34:-$AURORA_ROOT/aurora-fyne/go-glfw34}"

# --- патченный Fyne (KeepFocusOnTap для экранной клавиатуры) ----------------
export FYNE_PATCH_DIR="${FYNE_PATCH_DIR:-$HOME/.cache/cterm/fyne-patched}"

# --- pkg-config / заголовки --------------------------------------------------
export PKG_CONFIG_PATH="$AURORA_ROOT/pc:$AURORA_ROOT/usr/lib/pkgconfig:/usr/lib/pkgconfig"
export CGO_CFLAGS="-D_GNU_SOURCE -DEGL_NO_X11 -I$AURORA_ROOT/usr/include"
export CGO_LDFLAGS="-L$AURORA_ROOT/libs -lwayland-client -lwayland-cursor -lwayland-egl \
-lxkbcommon -lEGL -lGLESv2 -lpthread -lm -ldl"

# --- теги сборки ------------------------------------------------------------
# gui - обязателен для cmd/cterm (файлы под //go:build gui); wayland/gles/egl -
# стенд (см. 04-BUILD-RUN).
export AURORA_TAGS="${AURORA_TAGS:-gui wayland gles egl}"

# --- Mesa llvmpipe (программный GL) -----------------------------------------
export AURORA_MESA="${AURORA_MESA:-$AURORA_ROOT/mesa/usr/lib}"

# --- Wayland (lipstick) ------------------------------------------------------
export AURORA_UID="${AURORA_UID:-100000}"
export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$AURORA_UID}"
export WAYLAND_DISPLAY="${WAYLAND_DISPLAY:-/run/display/wayland-0}"
export DBUS_SESSION_BUS_ADDRESS="${DBUS_SESSION_BUS_ADDRESS:-unix:path=$XDG_RUNTIME_DIR/dbus/user_bus_socket}"

# --- Fyne --------------------------------------------------------------------
export FYNE_SCALE="${FYNE_SCALE:-2.5}"

# /home по умолчанию noexec: постоянное снятие noexec запрещено
# (аудит AUD-2-16); сборка/запуск — из каталогов с exec или bind-монтирования.
aurora_exec_home() {
    :
}
