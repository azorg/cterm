#!/bin/sh
# Сборка и установка RPM cterm на планшет Aurora (NS220).
#
# Цели Makefile (каталог cterm):
#   make aurora-rpm            — собрать RPM на планшете и положить в dist/
#   make aurora-rpm-install    — установить RPM из dist/ на планшет
#   (синоним: make aurora-install-rpm)
#
# Почему сборка НА ПЛАНШЕТЕ: бинарнику нужны cgo + wayland/EGL-заголовки
# стенда (<home>/opt), а rpmbuild — BusyBox-совместимый (см. 06-PACKAGING.md).
# Хост передаёт актуальные исходники по rsync и забирает готовый RPM в
# dist/ корня проекта.
#
# Переменные (можно задать в окружении или в make):
#   AURORA_HOST   root@192.0.2.15     адрес планшета (RNDIS или Wi-Fi)
#   AURORA_PASS   1234                пароль (для sshpass; пусто - ключи)
#   AURORA_DIR    <home>/work/cterm    каталог репозитория на планшете
#   AURORA_SYNC   1                   1 - передать исходники перед сборкой
#   AURORA_VER    0.0.3               версия RPM (по умолчанию VERSION.txt)
#   AURORA_RESTART 0                  1 - перезапустить приложение после установки
#
# Использование:
#   aurora-rpm.sh build [версия]
#   aurora-rpm.sh install [путь-к-rpm]
set -eu

# Корень РЕПОЗИТОРИЯ cterm: aurora/rpm -> aurora -> корень. Именно здесь
# лежат deploy/, doc/man/, VERSION.txt и go.mod (репозиторий самостоятельный,
# cterm больше не живёт внутри legacy-project).
HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)

SYS_HOME=${AURORA_SYS_HOME:-/home}
HOST=${AURORA_HOST:-root@192.0.2.15}
PASS=${AURORA_PASS-1234}
DIR=${AURORA_DIR:-$HOME/work/cterm}
VER=${AURORA_VER:-$(cat "$ROOT/VERSION.txt" 2>/dev/null || echo 0.0.0)}
VER=$(echo "$VER" | tr -d '[:space:]')
SYNC=${AURORA_SYNC:-1}
DIST=${AURORA_DIST:-$ROOT/dist}
# Стенд на планшете (08-DEVICE-FACTS.md): Go 1.27 и патченный GLFW v3.4
# под Wayland 1.19 (системные заголовки старее, чем требует апстрим).
GO_BIN=${AURORA_GO_BIN:-$SYS_HOME/opt/go127/bin}
GOPATH=${AURORA_GOPATH:-$SYS_HOME/opt/gopath127}
GLFW_DIR=${AURORA_GLFW_DIR:-$SYS_HOME/opt/aurora-fyne/go-glfw34}
# Теги через ЗАПЯТУЮ: ssh склеивает аргументы пробелами (кавычки теряются).
TAGS=${AURORA_TAGS:-gui,wayland,gles,egl}

log() { printf '== %s\n' "$*" >&2; }

# ssh_run — выполнить команду на планшете (команда читается со stdin, чтобы
# не экранировать кавычки в вызывающем коде).
ssh_run() {
	if [ -n "$PASS" ] && command -v sshpass >/dev/null 2>&1; then
		sshpass -p "$PASS" ssh -o StrictHostKeyChecking=no "$HOST" "$@"
	else
		ssh -o StrictHostKeyChecking=no "$HOST" "$@"
	fi
}

scp_run() {
	if [ -n "$PASS" ] && command -v sshpass >/dev/null 2>&1; then
		sshpass -p "$PASS" scp -o StrictHostKeyChecking=no "$@"
	else
		scp -o StrictHostKeyChecking=no "$@"
	fi
}

rsync_run() {
	if [ -n "$PASS" ] && command -v sshpass >/dev/null 2>&1; then
		sshpass -p "$PASS" rsync -a -e "ssh -o StrictHostKeyChecking=no" "$@"
	else
		rsync -a -e "ssh -o StrictHostKeyChecking=no" "$@"
	fi
}

# sync_sources — передать на планшет то, что нужно для сборки cterm и RPM.
# Исключаем .git/bin/dist/out: на планшете свои артефакты и кеши сборки.
sync_sources() {
	command -v rsync >/dev/null 2>&1 || {
		log "нет rsync (AURORA_SYNC=0, чтобы пропустить передачу)"
		exit 1
	}
	log "передаю исходники на $HOST:$DIR"
	# Передаём дерево целиком (список каталогов быстро устаревает: раньше
	# здесь были пути legacy-project — cmd cterm forked internal pkg provider
	# version, и на самостоятельном репозитории rsync падал). Исключаем
	# только артефакты: .git, bin, dist, out, отчёты покрытия и собранный
	# в корне бинарник cterm.
	rsync_run --exclude '.git' --exclude 'bin' --exclude 'dist' \
		--exclude 'aurora/rpm/out' --exclude '/cterm' \
		--exclude 'test-cover.*' --exclude '*.out' \
		"$ROOT/" "$HOST:$DIR/" ||
		{ log "rsync не удался (проверьте AURORA_HOST/AURORA_PASS)"; exit 1; }
}

# build_remote — собрать бинарник и RPM на планшете.
# Теги: gui (файлы cmd/cterm под //go:build gui) + wayland/gles/egl (стенд).
# Патч Fyne (KeepFocusOnTap) применяет scripts/build-cterm.sh; GLFW v3.4
# заменяем на патченный под Wayland 1.19 (<home>/opt/aurora-fyne/go-glfw34).
build_remote() {
	ver=$1
	log "сборка RPM $ver на планшете"
	ssh_run sh -s -- "$DIR" "$ver" "$GO_BIN" "$GOPATH" "$GLFW_DIR" "$TAGS" "$SYS_HOME" <<'REMOTE'
set -eu
DIR=$1; VER=$2; GO_BIN=$3; GOPATH=$4; GLFW_DIR=$5; TAGS=$6; SYS_HOME=$7
OPT=$SYS_HOME/opt
# /home на планшете смонтирован noexec (08-DEVICE-FACTS.md): тулчейн и
# бинарники из /home иначе не запускаются («sh: go: Permission denied»).
mount -o remount,exec "$SYS_HOME" 2>/dev/null || true
cd "$DIR"
export PATH="$GO_BIN:$PATH"
export GOPATH GOMODCACHE="$GOPATH/pkg/mod" GOCACHE="$OPT/gocache127"
export PKG_CONFIG_PATH="$OPT/pc:$OPT/usr/lib/pkgconfig:/usr/lib/pkgconfig"
export CGO_CFLAGS="-D_GNU_SOURCE -DEGL_NO_X11 -I$OPT/usr/include"
export CGO_LDFLAGS="-L$OPT/libs -lwayland-client -lwayland-cursor \
-lwayland-egl -lxkbcommon -lEGL -lGLESv2 -lpthread -lm -ldl"
export FYNE_PATCH_DIR="$OPT/fyne-patched"
go version

# GLFW v3.4: только патченный модуль стенда (апстримный требует более
# новый wayland-client: WL_MARSHAL_FLAG_DESTROY).
go mod edit -replace "github.com/go-gl/glfw/v3.4/glfw=$GLFW_DIR"
# ВАЖНО: после правки C-файлов ЭТОГО модуля Go-кеш может не увидеть
# изменение (модуль заменён «на месте»), и сборка останется старой.
# Лечение: go clean -cache (проверено 2026.12.04, баг 0014: без чистки
# wl_shell_surface_set_class в бинарник не попадал).

mkdir -p bin
sh scripts/build-cterm.sh -o bin/cterm -tags "$TAGS"
file bin/cterm | grep -q ARM || { echo "бинарник не ARM" >&2; exit 1; }
sh aurora/rpm/build-rpm.sh bin/cterm "$VER" >/dev/null
ls -l "aurora/rpm/out/cterm-$VER-1.armv7hl.rpm"
REMOTE
}

# fetch_rpm — забрать RPM в dist/ корня проекта.
fetch_rpm() {
	ver=$1
	mkdir -p "$DIST"
	remote="$DIR/aurora/rpm/out/cterm-$ver-1.armv7hl.rpm"
	log "забираю $remote -> $DIST/"
	scp_run "$HOST:$remote" "$DIST/" ||
		{ log "не удалось забрать RPM"; exit 1; }
	chmod 0644 "$DIST/cterm-$ver-1.armv7hl.rpm" 2>/dev/null || true
	log "готово: $DIST/cterm-$ver-1.armv7hl.rpm"
}

# newest_rpm — самый свежий RPM в dist/.
newest_rpm() {
	ls -t "$DIST"/cterm-*-1.*.rpm 2>/dev/null | head -1
}

cmd=${1:-build}
case "$cmd" in
build)
	ver=${2:-$VER}
	[ "$SYNC" = "1" ] && sync_sources
	build_remote "$ver"
	fetch_rpm "$ver"
	;;
install)
	rpm=${2:-}
	[ -n "$rpm" ] || rpm=$(newest_rpm)
	[ -n "$rpm" ] && [ -f "$rpm" ] || {
		log "нет RPM (сначала: make aurora-rpm; или укажите путь)"
		exit 1
	}
	base=$(basename "$rpm")
	log "устанавливаю $base на $HOST"
	scp_run "$rpm" "$HOST:/tmp/$base"
	ssh_run sh -s -- "$base" "${AURORA_RESTART:-0}" <<'REMOTE'
set -eu
BASE=$1; RESTART=$2
# --force: NEVRA может совпадать с установленной (0.0.21-1) — без него
# rpm -U молча НЕ заменит пакет (см. ERRORS E-0037);
# __transaction_validation: на Aurora отключён (rpmbuild-скрипты BusyBox).
rpm -U --force --nodeps --define '__transaction_validation %{nil}' "/tmp/$BASE"
echo "== rpm -q cterm"; rpm -q cterm
echo "== файлы"; ls -l /usr/bin/cterm /usr/bin/cterm-launcher
echo "== .desktop"; grep -E '^(Exec|TryExec)=' /usr/share/applications/cterm.desktop
if [ "$RESTART" = "1" ]; then
	killall cterm 2>/dev/null || true
	sleep 1
	su user -c '/usr/bin/cterm-launcher --mobile --mobile-fullscreen' \
		>/dev/null 2>&1 &
	echo "== приложение перезапущено (uid user)"
fi
REMOTE
	rm -f "/tmp/${base}" 2>/dev/null || true
	;;
*)
	echo "usage: $0 build [версия] | install [rpm]" >&2
	exit 2
	;;
esac
