set -euo pipefail
SYS_HOME=${AURORA_SYS_HOME:-/home}
OPT=$SYS_HOME/opt
V=$HOME/fyne-demo/vendor/github.com/go-gl/glfw/v3.3/glfw
grep -q "wl-shell-protocol.c" "$V"/c_glfw_lin.go || sed -i 's|#include "glfw/src/wayland-xdg-shell-client-protocol.c"|#include "glfw/src/wayland-xdg-shell-client-protocol.c"\n\t#include "glfw/src/wl-shell-protocol.c"|' "$V"/c_glfw_lin.go
grep -n "wl-shell-protocol.c" "$V"/c_glfw_lin.go
export PATH="$OPT/go/bin:$PATH" GOMODCACHE="$OPT/gopath/pkg/mod" GOCACHE="$OPT/gocache" GOPATH="$OPT/gopath"
export PKG_CONFIG_PATH="$OPT/pc:$OPT/glfw/lib/pkgconfig:$OPT/usr/lib/pkgconfig:/usr/lib/pkgconfig"
export CGO_CFLAGS="-D_GNU_SOURCE -DEGL_NO_X11 -I$OPT/usr/include -I$OPT/glfw/include"
export CGO_LDFLAGS="-L$OPT/glfw/lib -L$OPT/libs -lwayland-client -lwayland-cursor -lwayland-egl -lxkbcommon -lEGL -lGLESv2 -lpthread -lm -ldl"
cd "$HOME/fyne-demo"
go build -mod=vendor -tags "wayland gles egl" -o demo-wl . 2>&1 | tail -15
ls -lh demo-wl 2>/dev/null
