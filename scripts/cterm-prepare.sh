#!/bin/sh
# Подготовка хоста к сборке cterm (цель `make prepare`).
#
# Ставит ВСЁ, чего не хватает для `make build`, `make test-gui`, `make
# harness`, `make windows-gui` и `make doc`: компилятор и заголовки
# X11/OpenGL/EGL/GLES/Wayland (Fyne/GLFW), Xvfb и xdotool (стенды), mingw-w64
# (GUI под Windows), pandoc (руководство) и Go >= 1.27, если его нет или он
# старее (Go из репозиториев Debian стар - сборка на нём не пройдёт).
#
# Почему root: пакеты ставит системный менеджер, Go раскладывается в
# /usr/local. Проект не собирается и репозиторий не меняется - цель только
# готовит окружение; сборка остаётся за `make` от пользователя.
#
# Usage: cterm-prepare.sh [-n|--dry-run] [--minimal] [--no-go]
#   -n, --dry-run  только напечатать план (ничего не ставится);
#   --minimal      минимум для `make build` (без Xvfb, mingw и pandoc);
#   --no-go        не трогать Go (поставить только системные библиотеки).
#
# Поддерживаемые менеджеры пакетов: apt-get (Debian/Ubuntu/Astra/Mint),
# dnf (Fedora/RHEL/Alma/RedOS). Aurora OS собирается стендом aurora/, там
# свои заголовки Mesa (aurora/doc/FYNE-ON-AURORA.md); для неизвестного
# менеджера печатается список нужных пакетов.

set -eu

GO_MAJOR=1
GO_MINOR=27
GO_INDEX=https://go.dev/dl/?mode=json
GO_DL=https://go.dev/dl

usage() {
	cat <<'EOF'
usage: cterm-prepare.sh [-n|--dry-run] [--minimal] [--no-go]
  -n, --dry-run  print the plan only, install nothing
  --minimal      only what `make build` needs (no Xvfb, mingw, pandoc)
  --no-go        do not touch Go, system libraries only
EOF
}

dry_run=0
minimal=0
want_go=1

for arg in "$@"; do
	case $arg in
	-n | --dry-run) dry_run=1 ;;
	--minimal) minimal=1 ;;
	--no-go) want_go=0 ;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		echo "error: unknown argument: $arg" >&2
		usage >&2
		exit 1
		;;
	esac
done

if [ "$(id -u)" -ne 0 ]; then
	echo "error: prepare needs root - run 'sudo make prepare'" >&2
	exit 1
fi

# run - единственная точка исполнения команд: под --dry-run печатает.
run() {
	if [ "$dry_run" -eq 1 ]; then
		echo "  would run: $*"
		return 0
	fi
	echo ">>> $*"
	"$@"
}

pm=
for candidate in apt-get dnf; do
	if command -v "$candidate" >/dev/null 2>&1; then
		pm=$candidate
		break
	fi
done

# Списки пакетов по менеджеру. base - сборка, gui - Fyne/GLFW,
# test - стенды harness, mingw - make windows-gui, docs - pandoc.
case $pm in
apt-get)
	pkgs_base="gcc make pkg-config libc6-dev git ca-certificates curl"
	pkgs_gui="libgl1-mesa-dev libegl1-mesa-dev libgles2-mesa-dev
		xorg-dev libxkbcommon-dev libxkbcommon-x11-dev
		libwayland-dev wayland-protocols"
	pkgs_test="xvfb xauth x11-utils xdotool"
	pkgs_mingw="gcc-mingw-w64-x86-64"
	pkgs_docs="pandoc"
	;;
dnf)
	pkgs_base="gcc make pkgconf-pkg-config glibc-devel git ca-certificates curl"
	pkgs_gui="mesa-libGL-devel mesa-libEGL-devel mesa-libGLES-devel
		libX11-devel libXcursor-devel libXrandr-devel libXinerama-devel
		libXi-devel libXxf86vm-devel libxkbcommon-devel
		libxkbcommon-x11-devel wayland-devel wayland-protocols-devel"
	pkgs_test="xorg-x11-server-Xvfb xorg-x11-xauth xorg-x11-utils xdotool"
	pkgs_mingw="mingw64-gcc"
	pkgs_docs="pandoc"
	;;
*)
	echo "error: unsupported package manager (apt-get/dnf not found)" >&2
	echo "       install manually:" >&2
	echo "         build: gcc make pkg-config libc6-dev git curl" >&2
	echo "         Fyne:  libgl1-mesa-dev libegl1-mesa-dev libgles2-mesa-dev" >&2
	echo "                xorg-dev libxkbcommon-dev libxkbcommon-x11-dev" >&2
	echo "                libwayland-dev wayland-protocols" >&2
	echo "         tests: xvfb xauth x11-utils xdotool" >&2
	echo "         win:   gcc-mingw-w64-x86-64   docs: pandoc" >&2
	echo "         Go >= $GO_MAJOR.$GO_MINOR (https://go.dev/dl/)" >&2
	exit 1
	;;
esac

# pkg_install - обновление индекса (один раз) и установка пакетов.
pkg_updated=0
pkg_install() {
	if [ $# -eq 0 ]; then
		return 0
	fi
	if [ "$pkg_updated" -eq 0 ]; then
		case $pm in
		apt-get) run apt-get update ;;
		dnf) ;;
		esac
		pkg_updated=1
	fi
	case $pm in
	apt-get)
		run env DEBIAN_FRONTEND=noninteractive apt-get install -y \
			--no-install-recommends "$@"
		;;
	dnf) run dnf install -y "$@" ;;
	esac
}

# go_version_ok - есть ли подходящий Go ($1 - путь к go).
go_version_ok() {
	vers=$("$1" version 2>/dev/null) || return 1
	vers=${vers#go version go}
	major=${vers%%.*}
	rest=${vers#*.}
	minor=${rest%%.*}
	case $major in
	'' | *[!0-9]*) return 1 ;;
	esac
	case $minor in
	'' | *[!0-9]*) return 1 ;;
	esac
	if [ "$major" -gt "$GO_MAJOR" ]; then
		return 0
	fi
	[ "$major" -eq "$GO_MAJOR" ] && [ "$minor" -ge "$GO_MINOR" ]
}

go_arch() {
	case $1 in
	x86_64 | amd64) echo amd64 ;;
	aarch64 | arm64) echo arm64 ;;
	armv7l | armv6l) echo armv6l ;;
	i386 | i686) echo 386 ;;
	*) echo "" ;;
	esac
}

# install_go - официальный tarball Go в /usr/local (Go из репозиториев
# дистрибутива старее требуемого 1.27).
install_go() {
	arch=$(go_arch "$(uname -m)")
	if [ -z "$arch" ]; then
		echo "error: unsupported architecture: $(uname -m)" >&2
		echo "       install Go >= $GO_MAJOR.$GO_MINOR manually" >&2
		exit 1
	fi
	if [ "$dry_run" -eq 1 ]; then
		echo "  would install latest Go ($GO_MAJOR.$GO_MINOR+) for linux/$arch"
		echo "  would run: rm -rf /usr/local/go"
		echo "  would run: tar -C /usr/local -xzf <go tarball>"
		return 0
	fi
	tmpdir=$(mktemp -d) || exit 1
	chmod 700 "$tmpdir"
	# Одинарные кавычки: раскрытие переменной при выполнении trap, а не
	# при установке (инъекция через TMPDIR/tmpdir исключена).
	trap 'rm -rf -- "$tmpdir"' EXIT INT TERM
	idx="$tmpdir/go-index.json"
	curl -fsSL --proto '=https' --tlsv1.2 "$GO_INDEX" -o "$idx" || exit 1
	# Разбор JSON штатным парсером: версия, имя файла и sha256 (>= GO_MAJOR.GO_MINOR).
	python3 - "$idx" "$GO_MAJOR" "$GO_MINOR" "$arch" >"$tmpdir/go-info" <<'PYEOF' || {
import json, re, sys
path, major, minor, arch = sys.argv[1], int(sys.argv[2]), int(sys.argv[3]), sys.argv[4]
data = json.load(open(path, encoding="utf-8"))
for rel in data:
    ver = rel.get("version", "")
    m = re.fullmatch(r"go(\d+)\.(\d+)(?:\.(\d+))?", ver)
    if not m:
        continue
    if (int(m.group(1)), int(m.group(2))) < (major, minor):
        continue
    for f in rel.get("files", []):
        if f.get("os") == "linux" and f.get("arch") == arch and f.get("kind") == "archive":
            sha = f.get("sha256", "")
            fn = f.get("filename", "")
            if re.fullmatch(r"[0-9a-f]{64}", sha) and fn.endswith(".tar.gz"):
                print(ver, fn, sha)
                raise SystemExit(0)
raise SystemExit(1)
PYEOF
		echo "error: cannot detect Go >= $GO_MAJOR.$GO_MINOR ($GO_INDEX)" >&2
		exit 1
	}
	read -r version tarball sha <"$tmpdir/go-info" || true
	if [ -z "${version:-}" ] || [ -z "${tarball:-}" ] || [ -z "${sha:-}" ]; then
		echo "error: no sha256 for $tarball in $GO_INDEX" >&2
		exit 1
	fi
	# Скачиваем и проверяем во временный каталог; /usr/local/go заменяем
	# только после успешной распаковки (аудит AUD-2-23).
	run curl -fSL --proto '=https' --tlsv1.2 -o "$tmpdir/$tarball" "$GO_DL/$tarball"
	printf '%s  %s\n' "$sha" "$tmpdir/$tarball" | sha256sum -c - >/dev/null || {
		echo "error: sha256 mismatch for $tarball" >&2; exit 1; }
	mkdir -p "$tmpdir/unpack"
	run tar -C "$tmpdir/unpack" -xzf "$tmpdir/$tarball"
	[ -x "$tmpdir/unpack/go/bin/go" ] || { echo "error: bad Go archive" >&2; exit 1; }
	run rm -rf /usr/local/go
	run mv "$tmpdir/unpack/go" /usr/local/go

}

echo ">>> prepare: cterm build dependencies"
echo ">>> package manager: ${pm:-none}"

pkg_install $pkgs_base $pkgs_gui

if [ "$minimal" -eq 0 ]; then
	pkg_install $pkgs_test $pkgs_mingw $pkgs_docs
fi

if [ "$want_go" -eq 1 ]; then
	if command -v go >/dev/null 2>&1 && go_version_ok "$(command -v go)"; then
		echo ">>> Go: $("$(command -v go)" version) - ok"
	elif [ -x /usr/local/go/bin/go ] && go_version_ok /usr/local/go/bin/go; then
		echo ">>> Go: $(/usr/local/go/bin/go version) - ok"
	else
		echo ">>> Go >= $GO_MAJOR.$GO_MINOR not found - installing to /usr/local"
		install_go
		case ":$PATH:" in
		*:/usr/local/go/bin:*)
			;;
		*)
			echo ">>> add to PATH: export PATH=/usr/local/go/bin:\$PATH"
			;;
		esac
	fi
fi

echo ">>> done; next: make (or: make check)"
