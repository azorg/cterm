#!/bin/sh
# Сборка RPM cterm для Aurora 4 (armv7hl) из готового бинарника.
#
#   aurora/rpm/build-rpm.sh <arm-бинарник cterm> [версия]
#
# Готовый RPM: aurora/rpm/out/cterm-<версия>-1.armv7hl.rpm
# Внутри: /usr/bin/cterm, .desktop, иконки (svg+png), man-страницы cterm(1)
# и cterm.yaml(5). Запуск из меню Aurora — от пользователя (не root).
set -eu

# Корень РЕПОЗИТОРИЯ cterm (aurora/rpm -> aurora -> корень): здесь deploy/,
# doc/man и VERSION.txt. Раньше брался уровень выше (наследие, когда cterm
# жил внутри legacy-project) — в самостоятельном репозитории deploy/ не находился.
HERE=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)
BIN=${1:-}
VER=${2:-$(cat "$ROOT/VERSION.txt" 2>/dev/null || echo 0.0.0)}
VER=$(printf '%s' "$VER" | tr -d '[:space:]')
printf '%s' "$VER" | grep -Eq '^[0-9]+(\.[0-9]+)*(-[A-Za-z0-9._-]+)?$' || {
    echo "error: bad version: $VER" >&2; exit 2; }

[ -n "$BIN" ] && [ -f "$BIN" ] || { echo "usage: $0 <arm-binary> [version]" >&2; exit 2; }
case "$(file -b "$BIN")" in
*ARM*) ;;
*) echo "предупреждение: бинарник не ARM ($(file -b "$BIN"))" >&2 ;;
esac

TOP=$(mktemp -d "${TMPDIR:-/tmp}/cterm-rpm.XXXXXX")
trap 'rm -rf -- "$TOP"' EXIT INT TERM
SRC="$TOP/SOURCES/root"

mkdir -p "$TOP/SPECS" "$TOP/SOURCES" "$TOP/BUILD" "$TOP/RPMS" "$TOP/BUILDROOT"
mkdir -p "$SRC/usr/bin" "$SRC/usr/share/applications" \
	"$SRC/usr/share/icons/hicolor/scalable/apps" \
	"$SRC/usr/share/icons/hicolor/256x256/apps" \
	"$SRC/usr/share/man/man1" "$SRC/usr/share/man/man5"

install -m 755 "$BIN" "$SRC/usr/bin/cterm"
install -m 644 "$ROOT/deploy/cterm.desktop" \
	"$SRC/usr/share/applications/cterm.desktop"
# Ярлык cterm (debian) в основной RPM не включается (аудит AUD-2-16):
# он отключает песочницу sailjail; выносится в отдельный пакет разработчика.
install -m 755 "$HERE/cterm-launcher.sh" "$SRC/usr/bin/cterm-launcher"
install -m 644 "$ROOT/deploy/cterm.svg" \
	"$SRC/usr/share/icons/hicolor/scalable/apps/cterm.svg"
install -m 644 "$ROOT/deploy/cterm.png" \
	"$SRC/usr/share/icons/hicolor/256x256/apps/cterm.png"
for m in cterm.1 cterm.yaml.5; do
	f="$ROOT/doc/man/$m"
	if [ -f "$f" ]; then
		sec=${m##*.}
		gzip -9 -c "$f" >"$SRC/usr/share/man/man$sec/$m.gz"
	fi
done

cp "$HERE/cterm.spec" "$TOP/SPECS/cterm.spec"
# - __spec_install_post/__os_install_post отключаем: на Aurora BusyBox-xargs
#   не понимает `-d`, и brp-compress падал (man-страницы уже сжаты нами);
# - debuginfo не нужен (Go-бинарник).
rpmbuild -bb --quiet \
	--define "_topdir $TOP" \
	--define "ver $VER" \
	--define "_build_id_links none" \
	--define "debug_package %{nil}" \
	--define "__spec_install_post %{nil}" \
	--define "__os_install_post %{nil}" \
	"$TOP/SPECS/cterm.spec"

mkdir -p "$HERE/out"
cp "$TOP"/RPMS/armv7hl/cterm-"$VER"-1*.rpm "$HERE/out/" 2>/dev/null || \
	cp "$TOP"/RPMS/*/cterm-"$VER"-1*.rpm "$HERE/out/"
ls -lh "$HERE/out/cterm-$VER-1"*.rpm
