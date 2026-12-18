#!/bin/sh
# File: "install-desktop-icon.sh"
# Ярлык cterm на рабочем столе пользователя (цель `make install`).
#
# Почему отдельным скриптом: ярлык нужен пользователю, а установка идёт
# от root (`sudo make install`). Скрипт вычисляет каталог рабочего стола
# $SUDO_USER, подставляет абсолютный путь в Exec/TryExec и возвращает
# владельца файла пользователю - иначе на рабочем столе появился бы
# root-овый файл, который рабочий стол не запускает.
#
# Использование:
#   install-desktop-icon.sh ENTRY DESKBIN DIR DESTDIR SUDO_USER [ICON]
#   install-desktop-icon.sh --remove "" "" DIR DESTDIR SUDO_USER [ICON]
#
#   ENTRY     шаблон .desktop с @BINDIR@, @HOME@ и @ICON@
#             (deploy/cterm-linux.desktop)
#   DESKBIN   каталог с бинарником, подставляется вместо @BINDIR@
#   DIR       каталог ярлыка; пусто - вычислить по SUDO_USER/вызывающему
#   DESTDIR   непустой - пакетная установка: домашний каталог не трогаем
#   SUDO_USER пользователь, от имени которого вызван sudo (может быть пуст)
#   ICON      абсолютный путь к PNG; пусто - вывести из каталога DESKBIN
#             (<dirname DESKBIN>/share/icons/hicolor/256x256/apps/cterm.png)
#
# Молча выходит успешно, если рабочего стола нет (сервер, контейнер,
# установка без HOME): отсутствие ярлыка не должно валить установку.

set -eu

# --remove снимает ярлык; после сдвига позиции аргументов те же.
remove=0
if [ "$1" = "--remove" ]; then
	remove=1
	shift
fi

entry=$1
deskbin=$2
dir=$3
destdir=$4
sudo_user=$5
icon=${6:-}
if [ -z "$icon" ]; then
	icon=$(dirname "$deskbin")/share/icons/hicolor/256x256/apps/cterm.png
fi

# Пакетная установка (make install DESTDIR=...) чужой каталог не трогает.
if [ -n "$destdir" ]; then
	exit 0
fi

# Кому принадлежит рабочий стол: при sudo - $SUDO_USER, иначе вызывающий.
home=${HOME:-}
owner=$(id -un)
if [ -n "$sudo_user" ] && [ "$sudo_user" != "root" ]; then
	owner=$sudo_user
	home=$(getent passwd "$owner" | cut -d: -f6)
fi
if [ -z "$home" ] || [ ! -d "$home" ]; then
	exit 0
fi

# Каталог рабочего стола: явный DIR, иначе xdg-user-dir для этого HOME,
# иначе обычные варианты (с русской локалью каталог называется иначе).
if [ -z "$dir" ]; then
	if command -v xdg-user-dir >/dev/null 2>&1; then
		dir=$(HOME="$home" xdg-user-dir DESKTOP 2>/dev/null || true)
	fi
	if [ -z "$dir" ] || [ "$dir" = "$home" ] || [ ! -d "$dir" ]; then
		for cand in "$home/Desktop" "$home/Рабочий стол" "$home/Рабочий_стол"; do
			if [ -d "$cand" ]; then
				dir=$cand
				break
			fi
		done
	fi
fi
if [ -z "$dir" ] || [ ! -d "$dir" ]; then
	exit 0
fi

# Все операции с пользовательским каталогом выполняем от имени владельца,
# а не от root: иначе возможна подмена файла симлинком/гонка chown.
if [ "$(id -u)" = "0" ] && [ "$owner" != "root" ] && \
	[ "${CTERM_DESKTOP_AS_USER:-}" != "1" ]; then
	if command -v runuser >/dev/null 2>&1; then
		exec runuser -u "$owner" -- env HOME="$home" \
			CTERM_DESKTOP_AS_USER=1 "$0" "$@"
	fi
	exec su -s /bin/sh "$owner" -c \
		"HOME='$home' CTERM_DESKTOP_AS_USER=1 '$0' '$@'"
fi

target=$dir/cterm.desktop

if [ "$remove" = "1" ]; then
	rm -f "$target"
	echo ">>> desktop icon removed: $target"
	exit 0
fi

# Отпечаток прежнего ярлыка: чужой файл с тем же именем не перезаписываем.
# Свой - узнаём по строке «Name=cterm» и признаку «сделан make install».
if [ -f "$target" ] && ! grep -q '^Name=cterm$' "$target"; then
	echo ">>> desktop icon: $target exists and is not cterm - skipped" >&2
	exit 0
fi

# Значения подставляются в sed: экранируем символы, значимые для шаблона
# замены (разделитель |, & и обратная косая черта). Пути берутся из
# аргументов/домашнего каталога, но имя пользователя может содержать их.
escape_sed() { printf '%s' "$1" | sed 's/[\\&|]/\\&/g'; }
bindir_esc=$(escape_sed "$deskbin")
home_esc=$(escape_sed "$home")
icon_esc=$(escape_sed "$icon")

tmp=$(mktemp "$dir/.cterm.desktop.XXXXXX") || exit 0
sed -e "s|@BINDIR@|$bindir_esc|g" \
	-e "s|@HOME@|$home_esc|g" \
	-e "s|@ICON@|$icon_esc|g" \
	"$entry" > "$tmp"
chmod 0755 "$tmp"
mv -f "$tmp" "$target"

# Владелец - пользователь: корневой ярлык рабочий стол не запускает.
if [ "$(id -un)" != "$owner" ]; then
	chown "$owner" "$target" 2>/dev/null || true
fi

echo ">>> desktop icon: $target"
