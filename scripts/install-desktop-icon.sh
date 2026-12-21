#!/bin/sh
# File: "install-desktop-icon.sh"
# Ярлык cterm на рабочем столе пользователя (цель `make install`).
#
# Использование:
#   install-desktop-icon.sh ENTRY DESKBIN DIR DESTDIR SUDO_USER [ICON]
#   install-desktop-icon.sh --remove "" "" DIR DESTDIR SUDO_USER [ICON]
#
# Молча выходит успешно, если рабочего стола нет.
set -eu

remove=0
if [ "${1:-}" = "--remove" ]; then
	remove=1
	shift
fi

entry=${1:-}
deskbin=${2:-}
dir=${3:-}
destdir=${4:-}
sudo_user=${5:-}
icon=${6:-}
if [ -z "$icon" ] && [ -n "$deskbin" ]; then
	icon=$(dirname "$deskbin")/share/icons/hicolor/256x256/apps/cterm.png
fi

if [ -n "$destdir" ]; then
	exit 0
fi

# Владелец/домашний каталог: при sudo - $SUDO_USER, иначе вызывающий.
home=${HOME:-}
owner=$(id -un)
if [ -n "$sudo_user" ] && [ "$sudo_user" != "root" ]; then
	case "$sudo_user" in
	*[!A-Za-z0-9._-]*|"") exit 0 ;;
	esac
	owner=$sudo_user
	home=$(getent passwd "$owner" | cut -d: -f6)
fi
if [ -z "$home" ] || [ ! -d "$home" ]; then
	exit 0
fi

# Сброс привилегий: только по uid (флаг окружения не отключает сброс,
# аудит AUD-2-02). Аргументы передаются позиционно/через окружение без
# интерполяции в строку -c (аудит AUD-2-57).
if [ "$(id -u)" = "0" ] && [ "$owner" != "root" ]; then
	if command -v runuser >/dev/null 2>&1; then
		if [ "$remove" = "1" ]; then
			exec runuser -u "$owner" -- env HOME="$home" "$0" --remove \
				"$entry" "$deskbin" "$dir" "$destdir" "$sudo_user" "$icon"
		fi
		exec runuser -u "$owner" -- env HOME="$home" "$0" \
			"$entry" "$deskbin" "$dir" "$destdir" "$sudo_user" "$icon"
	fi
	# su: фиксированная строка команды, значения — в переменных окружения.
	export CDI_SELF="$0" CDI_REMOVE="$remove" CDI_ENTRY="$entry" \
		CDI_DESKBIN="$deskbin" CDI_DIR="$dir" CDI_DESTDIR="$destdir" \
		CDI_USER="$sudo_user" CDI_ICON="$icon" CDI_HOME="$home"
	exec su -m -s /bin/sh "$owner" -c \
		'CDI_HOME="$CDI_HOME"; export CDI_HOME; if [ "$CDI_REMOVE" = 1 ]; then exec "$CDI_SELF" --remove "$CDI_ENTRY" "$CDI_DESKBIN" "$CDI_DIR" "$CDI_DESTDIR" "$CDI_USER" "$CDI_ICON"; else exec "$CDI_SELF" "$CDI_ENTRY" "$CDI_DESKBIN" "$CDI_DIR" "$CDI_DESTDIR" "$CDI_USER" "$CDI_ICON"; fi'
fi

# Каталог рабочего стола вычисляется уже от имени владельца (аудит AUD-2-22).
if [ -z "$dir" ]; then
	if command -v xdg-user-dir >/dev/null 2>&1; then
		dir=$(HOME="$home" xdg-user-dir DESKTOP 2>/dev/null || true)
	fi
	if [ -z "$dir" ] || [ "$dir" = "$home" ] || [ ! -d "$dir" ]; then
		for cand in "$home/Desktop" "$home/Рабочий стол" "$home/Рабочий_стол"; do
			if [ -d "$cand" ] && [ ! -L "$cand" ]; then
				dir=$cand
				break
			fi
		done
	fi
fi
if [ -z "$dir" ] || [ ! -d "$dir" ] || [ -L "$dir" ]; then
	exit 0
fi

target=$dir/cterm.desktop

if [ "$remove" = "1" ]; then
	[ ! -L "$target" ] && rm -f -- "$target"
	echo ">>> desktop icon removed: $target"
	exit 0
fi

# Симлинк цели не перезаписываем и по нему не читаем (аудит AUD-2-22).
[ ! -L "$target" ] || exit 0

if [ -f "$target" ] && ! grep -q '^Name=cterm$' "$target"; then
	echo ">>> desktop icon: $target exists and is not cterm - skipped" >&2
	exit 0
fi

escape_sed() { printf '%s' "$1" | sed 's/[\\&|]/\\&/g'; }
bindir_esc=$(escape_sed "$deskbin")
home_esc=$(escape_sed "$home")
icon_esc=$(escape_sed "$icon")
# В Exec= путях % — field code Desktop Entry, экранируем %%.
bindir_exec=$(printf '%s' "$deskbin" | sed 's/%/%%/g; s/[\\&|]/\\&/g')

tmp=$(mktemp "$dir/.cterm.desktop.XXXXXX") || exit 0
trap 'rm -f -- "$tmp"' EXIT INT TERM
sed -e "s|@BINDIR@|$bindir_esc|g" \
	-e "s|Exec=\"$bindir_exec/cterm\"|Exec=\"$bindir_exec/cterm\"|g" \
	-e "s|@HOME@|$home_esc|g" \
	-e "s|@ICON@|$icon_esc|g" \
	"$entry" > "$tmp"
chmod 0755 "$tmp"
[ ! -L "$target" ] || { rm -f -- "$tmp"; exit 0; }
mv -f -- "$tmp" "$target"
trap - EXIT INT TERM

if [ "$(id -un)" != "$owner" ]; then
	# После mv файловый chown от root запрещён: сюда попадаем только если
	# владелец не совпал (например, root запустил без sudo).
	echo ">>> desktop icon: $target (owner mismatch)" >&2
fi
echo ">>> desktop icon: $target"
