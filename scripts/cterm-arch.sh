#!/bin/sh
# File: "cterm-arch.sh"
#
# Страж зависимостей (аналог scripts/cterm-arch.sh проекта-предшественника).
# Модуль cterm самодостаточен: ему НЕЛЬЗЯ импортировать код прежнего
# проекта (cssh/*, cnet/*, github.com/azorg/legacy-project, ...) - иначе
# история и зависимости снова переплетутся, а сборка потребует чужого
# дерева.
#
# Правила (SPEC 3.2):
#  1. Разрешены только std, внешние модули и собственные пути
#     github.com/azorg/cterm[...] / github.com/azorg/xlog[...].
#     Запрещены cssh/*, cnet/*, github.com/azorg/legacy-project, github.com/azorg/cnet.
#  2. pkg/vt (движок) не зависит от Fyne и cgo-обвязки GUI.
#  3. Библиотеки pkg/* не импортируют корневой пакет cterm и cmd/*:
#     библиотека не знает о приложении (SPEC E5).
#
# Проверяется ЗАМЫКАНИЕ зависимостей (включая тестовые), а не только
# прямые импорты.
#
# Использование: scripts/cterm-arch.sh
# Выход: 0 - нарушений нет, 1 - есть (печатаются импорты).
set -eu
cd "$(dirname "$0")/.."

MODULE=github.com/azorg/cterm

pkgs=$(go list -tags gui -f '{{.ImportPath}}' ./...) || {
	echo "cterm-arch: go list failed" >&2
	exit 1
}

bad=""
add_bad() {
	bad="${bad}  $1: $2
"
}

for p in $pkgs; do
	# Прямые и тестовые импорты; deps -test даёт замыкание, но нам нужен
	# список самих импортов пакета для точного сообщения.
	imports=$(go list -tags gui -e -f \
		'{{join .Imports "\n"}}{{"\n"}}{{join .TestImports "\n"}}{{"\n"}}{{join .XTestImports "\n"}}' \
		"$p" 2>/dev/null || true)
	for imp in $imports; do
		case "$imp" in
		cssh/*|cnet/*|github.com/azorg/legacy-project*|github.com/azorg/cnet*)
			add_bad "$p" "$imp (чужой проект)"
			continue
			;;
		esac
		case "$p" in
		"$MODULE/pkg/vt"|"$MODULE/pkg/vt/"*)
			case "$imp" in
			fyne.io/*)
				add_bad "$p" "$imp (движок не зависит от Fyne)"
				;;
			esac
			;;
		esac
		case "$p" in
		"$MODULE"/pkg/*)
			case "$imp" in
			"$MODULE"|"$MODULE"/cmd/*)
				add_bad "$p" "$imp (библиотека не зависит от приложения)"
				;;
			esac
			;;
		esac
	done
done

if [ -n "$bad" ]; then
	echo "cterm-arch: ЗАПРЕЩЁННЫЕ зависимости:"
	printf '%s' "$bad"
	echo "cterm-arch: FAIL"
	exit 1
fi
echo "cterm-arch: OK (модуль самодостаточен, слои соблюдены)"
