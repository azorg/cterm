#!/usr/bin/env bash
# harness/corridor.sh — коридорные прогоны реальных программ (SPEC Q3).
#
# Для каждой программы: свой Xvfb (и xfwm4, если есть), cterm с этой
# программой, несколько нажатий, снимок ОКНА и проверки:
#   - приложение живо (окно существует);
#   - в окне есть содержимое (число уникальных цветов больше порога);
#   - в журнале нет panic/fatal error/SIGSEGV.
#
# Использование:
#   harness/corridor.sh              # все программы
#   harness/corridor.sh vim htop     # только указанные
#
# Переменные:
#   CTERM_BIN      - бинарник (по умолчанию ../bin/cterm);
#   CORRIDOR_DIR   - куда класть снимки (по умолчанию временный каталог);
#   CORRIDOR_SCALE - масштаб Fyne (например 1.4 - прогон HiDPI);
#   CORRIDOR_WM=0  - не запускать оконный менеджер.
#
# Код возврата: 0 - все программы прошли, 1 - есть падения.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"
shots="${CORRIDOR_DIR:-$(mktemp -d)}"
scale="${CORRIDOR_SCALE:-}"
use_wm="${CORRIDOR_WM:-1}"
mkdir -p "$shots"

for tool in Xvfb xdotool xdpyinfo xwd convert xwininfo pgrep; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "skip: нет $tool"
		exit 0
	}
done
[ -x "$bin" ] || {
	echo "skip: нет $bin (соберите make cterm)"
	exit 0
}

rc=0
declare -a failed=()

# start_xvfb поднимает X-сервер на свободном дисплее.
start_xvfb() {
	local d
	for d in $(seq 60 100); do
		if DISPLAY=":$d" xdpyinfo >/dev/null 2>&1; then
			continue # дисплей уже занят (чей-то Xvfb) - не трогаем
		fi
		Xvfb ":$d" -screen 0 1600x1000x24 >"$tmp/xvfb.log" 2>&1 &
		xvfb_pid=$!
		sleep 0.4
		if xdpyinfo -display ":$d" >/dev/null 2>&1; then
			DISPLAY=":$d"
			export DISPLAY
			return 0
		fi
		kill "$xvfb_pid" 2>/dev/null
		xvfb_pid=""
	done
	return 1
}

# unique_colors возвращает число уникальных цветов в окне.
#
# Снимок повторяется: окно могло ещё не отрисоваться (первый кадр) или
# X-сервер не успел отдать пиксели.
unique_colors() {
	local win="$1" png="$2" i colors
	for i in 1 2 3; do
		if xwd -id "$win" -silent >"$tmp/shot.xwd" 2>/dev/null &&
			convert "$tmp/shot.xwd" "$png" 2>/dev/null; then
			colors="$(convert "$png" -format '%k' info: 2>/dev/null)"
			if [ -n "$colors" ]; then
				echo "$colors"
				return 0
			fi
		fi
		sleep 0.5
	done
	return 1
}

# last_grid выводит "cols rows" из журнала: последняя строка terminal
# resize, иначе строка старта сеанса. При запуске сразу с -g сетка не
# менялась, и строки resize в журнале нет (раньше проверки молча
# пропускались, а HiDPI считал cols=1 rows=1 и падал).
last_grid() {
	local log line c r
	log="$(sed 's/\x1b\[[0-9;]*m//g' "$1" | tr -d '\r')"
	line="$(printf '%s\n' "$log" | grep 'terminal resize' | tail -1)"
	if [ -z "$line" ]; then
		line="$(printf '%s\n' "$log" | grep 'terminal session started' | tail -1)"
	fi
	c="$(printf '%s\n' "$line" | awk '{for (i = NF; i >= 1; i--) if ($i ~ /^cols=/) {sub(/^cols=/, "", $i); print $i; exit}}')"
	r="$(printf '%s\n' "$line" | awk '{for (i = NF; i >= 1; i--) if ($i ~ /^rows=/) {sub(/^rows=/, "", $i); print $i; exit}}')"
	printf '%s %s' "$c" "$r"
}

# run_case запускает одну программу и проверяет результат.
# run_case <имя> <снимок> <команда...> -- <нажатия>
run_case() {
	local name="$1" shot="$2"
	shift 2
	local -a cmd=()
	while [ "$#" -gt 0 ] && [ "$1" != "--" ]; do
		cmd+=("$1")
		shift
	done
	[ "$#" -gt 0 ] && shift
	local -a keys=("$@")

	tmp="$(mktemp -d)"
	start_xvfb || {
		echo "FAIL $name: не удалось запустить Xvfb"
		rc=1
		failed+=("$name")
		return
	}
	# Оконный менеджер запускаем, только если его ещё нет: чужой WM
	# (рабочий стол пользователя) не трогаем и не дублируем. Свой WM
	# запоминаем PID и снимаем ТОЛЬКО его (pkill -x xfwm4 убил бы WM на
	# других дисплеях, в т.ч. рабочий стол пользователя).
	if [ "$use_wm" != "0" ] && command -v xfwm4 >/dev/null 2>&1 &&
		! pgrep -x xfwm4 >/dev/null 2>&1; then
		xfwm4 >"$tmp/wm.log" 2>&1 &
		wm_pid=$!
		sleep 0.5
	fi

	# env - чтобы пустой массив переменных не превратился в команду.
	local -a env_extra=()
	[ -n "$scale" ] && env_extra=(FYNE_SCALE="$scale")
	# setsid: приложение и его дочерние программы - в своей сессии,
	# cleanup снимает их одной группой (иначе флуд-циклы остаются сиротами
	# и жгут процессор).
	setsid env XDG_CONFIG_HOME="$tmp/cfg" XDG_STATE_HOME="$tmp/state" \
		TMUX_TMPDIR="$tmp/tmux" \
		"${env_extra[@]}" "$bin" -g 100x30 -log-level debug -e "${cmd[@]}" \
		>"$tmp/log" 2>&1 &
	cterm_pid=$!

	# Ждём окно приложения.
	local win=""
	for _ in $(seq 1 150); do
		win="$(xdotool search --pid "$cterm_pid" 2>/dev/null | head -1)"
		[ -n "$win" ] && break
		sleep 0.1
	done
	if [ -z "$win" ]; then
		echo "FAIL $name: окно не появилось (см. $tmp/log)"
		rc=1
		failed+=("$name")
		cleanup_case
		return
	fi
	xdotool windowactivate --sync "$win" 2>/dev/null
	sleep 2

	# Нажатия: каждое - отдельный аргумент (type:... - ввод текста).
	if [ "${#keys[@]}" -gt 0 ]; then
		local k
		for k in "${keys[@]}"; do
			[ -z "$k" ] && continue
			case "$k" in
			type:*) xdotool type --clearmodifiers "${k#type:}" ;;
			*) xdotool key --clearmodifiers "$k" ;;
			esac
			sleep 0.4
		done
		sleep 1
	fi

	local colors
	colors="$(unique_colors "$win" "$shot")"
	local ok=1
	[ -n "$colors" ] && [ "$colors" -gt 8 ] || {
		echo "FAIL $name: окно пустое (уникальных цветов: ${colors:-нет})"
		ok=0
	}
	if grep -Eiq 'panic:|fatal error:|SIGSEGV|SIGABRT' "$tmp/log"; then
		echo "FAIL $name: паника в журнале:"
		sed 's/\x1b\[[0-9;]*m//g' "$tmp/log" | grep -E 'panic:|fatal error:' |
			head -5
		ok=0
	fi
	# Сетка должна быть 100x30 и кратной клетке (нет полос).
	local gc gr cells
	read -r gc gr <<<"$(last_grid "$tmp/log")"
	if [ -n "$gc" ] && [ -n "$gr" ]; then
		cells="${gc}x${gr}"
		[ "$cells" = "100x30" ] || {
			echo "FAIL $name: сетка $cells, ожидалось 100x30"
			ok=0
		}
	fi

	if [ "$ok" = "1" ]; then
		check_hidpi "$name" "$win" || ok=0
	fi

	if [ "$ok" = "1" ]; then
		echo "OK   $name (цветов: $colors, снимок: $shot)"
	else
		rc=1
		failed+=("$name")
		echo "     журнал: $tmp/log"
	fi
	cleanup_case
}

# check_hidpi проверяет, что масштаб Fyne применён: физический размер окна
# равен логическому (сетка x метрика клетки) умноженному на масштаб.
#
# Под Xvfb масштаб задаётся переменной FYNE_SCALE (CORRIDOR_SCALE):
# логический размер остаётся 100x30 клеток, а растр и окно растут.
check_hidpi() {
	local name="$1" win="$2"
	[ -n "$scale" ] || return 0
	local line cols rows cw ch phys want_w want_h
	line="$(sed 's/\x1b\[[0-9;]*m//g' "$tmp/log" | grep 'snap window' | tail -1)"
	# Сетку берём из событий терминала (resize/старт сеанса), а не из
	# строки snap: при старте сразу с -g snap видит grid=[1 1].
	read -r cols rows <<<"$(last_grid "$tmp/log")"
	cw="$(echo "$line" | sed -n 's/.*cell_w=\([0-9.]*\) .*/\1/p')"
	ch="$(echo "$line" | sed -n 's/.*cell_h=\([0-9.]*\) .*/\1/p')"
	phys="$(xwininfo -id "$win" 2>/dev/null |
		awk '/Width:/{w=$2}/Height:/{h=$2}END{print w" "h}')"
	[ -n "$cols" ] && [ -n "$cw" ] || {
		echo "FAIL $name: не удалось прочитать метрики клетки"
		return 1
	}
	read -r want_w want_h <<<"$(awk -v c="$cols" -v r="$rows" -v cw="$cw" \
		-v ch="$ch" -v s="$scale" 'BEGIN{printf "%d %d", c*cw*s, r*ch*s}')"
	read -r got_w got_h <<<"$phys"
	local dw=$((got_w - want_w)) dh=$((got_h - want_h))
	if [ "${dw#-}" -gt 3 ] || [ "${dh#-}" -gt 3 ]; then
		echo "FAIL $name: HiDPI не применён: окно ${got_w}x${got_h}," \
			"ожидалось ${want_w}x${want_h} (масштаб $scale)"
		return 1
	fi
	return 0
}

# cleanup_case завершает приложение, X-сервер и (если запускали) WM.
cleanup_case() {
	if [ -n "${cterm_pid:-}" ]; then
		kill -- -"$cterm_pid" 2>/dev/null
		kill "$cterm_pid" 2>/dev/null
	fi
	[ -n "${xvfb_pid:-}" ] && kill "$xvfb_pid" 2>/dev/null
	# WM снимаем ТОЛЬКО свой (по PID): pkill -x xfwm4 убил бы и WM на
	# других дисплеях, включая рабочий стол пользователя.
	if [ -n "${wm_pid:-}" ]; then
		kill "$wm_pid" 2>/dev/null
		wm_pid=""
	fi
	cterm_pid=""
	xvfb_pid=""
	if [ -n "${tmp:-}" ]; then
		if [ "$rc" = "0" ]; then
			rm -rf -- "$tmp"
		else
			echo "corridor: артефакты: $tmp" >&2
		fi
	fi
}

# При аварийном выходе (Ctrl+C, ошибка) тоже убираем за собой.
trap 'cleanup_case; exit 1' INT TERM
trap 'cleanup_case' EXIT

# run_named запускает программу по имени (команда и нажатия - в таблице).
run_named() {
	case "$1" in
	bash)
		run_case bash "$shots/bash.png" bash --norc -i -- \
			"type:echo corridor-ok" Return
		;;
	vim)
		run_case vim "$shots/vim.png" vim -u NONE /etc/hostname -- \
			i "type:corridor" Escape
		;;
	mc)
		run_case mc "$shots/mc.png" mc -u --
		;;
	htop)
		run_case htop "$shots/htop.png" htop --
		;;
	dialog)
		run_case dialog "$shots/dialog.png" \
			sh -c 'dialog --msgbox "corridor: dialog" 10 40; sleep 30' --
		;;
	tmux)
		# Свой сервер tmux в каталоге прогона: иначе сессия с тем же
		# именем конфликтует с уже запущенным сервером (и окно пустое).
		run_case tmux "$shots/tmux.png" tmux -f /dev/null new-session \
			-s "corridor-$$" --
		;;
	nano)
		run_case nano "$shots/nano.png" nano "$shots/corridor-nano.txt" -- \
			"type:corridor"
		;;
	less)
		run_case less "$shots/less.png" \
			sh -c 'seq 1 300 | less; sleep 30' --
		;;
	*)
		echo "skip: неизвестная программа $1"
		;;
	esac
}

all=(bash vim mc htop dialog tmux nano less)
list=("$@")
[ "${#list[@]}" -eq 0 ] && list=("${all[@]}")

echo "== коридорные прогоны: ${list[*]}"
[ -n "$scale" ] && echo "   масштаб Fyne: $scale"
for prog in "${list[@]}"; do
	run_named "$prog"
done

echo
if [ "$rc" -eq 0 ]; then
	echo "OK: все программы прошли (снимки: $shots)"
else
	echo "FAIL: проблемы в: ${failed[*]} (снимки: $shots)"
fi
exit "$rc"

