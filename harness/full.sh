#!/usr/bin/env bash
# harness/full.sh — ПОЛНЫЙ прогон cterm (SPEC Q3): юнит-тесты,
# e2e-сценарии окна/вкладок/настроек, коридорные прогоны реальных программ,
# HiDPI и стресс на тяжёлом выводе. Один отчёт, один код возврата.
#
# Этапы:
#   1. go vet + go test -race (pkg/vt, pkg/fyneterm, cterm) + сборка GUI;
#   2. harness/tabs-window.sh — вкладки, окно настроек (в т.ч. из
#      второй вкладки), OSC-заголовки; harness/osk-state.sh —
#      клавиатура при сохранённом key-scale (E-0038); fullscreen.sh — F11
#      и геометрия до разворота (баг 0057); harness/tiles.sh —
#      режимы вкладки<->плитки, границы, сплит, восстановление (U4);
#   2f. harness/touch-scroll.sh — протяжка пальцем/ЛКМ листает
#      историю в --mobile и выделяет текст на десктопе (план 0062, U-95);
#      harness/osk-drag.sh — ручка высоты OSK уменьшает клавиатуру
#      плавно, --mobile после --reset стартует с обычной клавиатурой
#      (баги 0192/0193).
#   3. harness/corridor.sh — bash, vim, mc, htop, dialog, tmux, nano,
#      less под Xvfb (снимки, содержимое, сетка, отсутствие паник);
#   4. HiDPI: corridor.sh с FYNE_SCALE=1.4 (проверка, что окно выросло в
#      масштаб, а сетка осталась 100x30);
#   5. stress-find.sh — `find /` под -race и в GUI (долго).
#
# Использование:
#   harness/full.sh              # всё (10-15 минут)
#   FULL_STRESS=0 harness/full.sh   # без стресса (быстро)
#   FULL_HIDPI=0 harness/full.sh    # без HiDPI
#
# Переменные: CTERM_BIN (бинарник), FULL_LOG_DIR (журналы этапов),
# FULL_STRESS=0/1, FULL_HIDPI=0/1.
#
# Код возврата: 0 - все этапы прошли, 1 - есть падения.
set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
bin="${CTERM_BIN:-$root/bin/cterm}"
if [ -n "${FULL_LOG_DIR:-}" ]; then
	logs=$FULL_LOG_DIR
	own_logs=0
else
	logs=$(mktemp -d)
	own_logs=1
fi
cleanup_full() {
	if [ "${own_logs:-0}" = 1 ] && [ -d "$logs" ]; then
		rm -rf -- "$logs"
	fi
}
trap cleanup_full EXIT INT TERM
do_stress="${FULL_STRESS:-1}"
do_hidpi="${FULL_HIDPI:-1}"
mkdir -p "$logs"

rc=0
declare -a results=()

# run_stage <имя> <команда...> — запускает этап и запоминает результат.
run_stage() {
	local name="$1"
	shift
	# Имя этапа может содержать '/' и пробелы: для файла журнала чистим.
	local safe
	safe="$(printf '%s' "$name" | tr -c 'a-zA-Z0-9._-' '-')"
	local log="$logs/$safe.log"
	local start end status
	start="$(date +%s)"
	printf '== %-28s ... ' "$name"
	"$@" >"$log" 2>&1
	status=$?
	end="$(date +%s)"
	if [ "$status" -eq 0 ]; then
		printf 'OK (%d c)\n' "$((end - start))"
		results+=("OK   $name ($((end - start)) c)")
	else
		printf 'FAIL (%d c)\n' "$((end - start))"
		tail -20 "$log" | sed 's/^/     /'
		results+=("FAIL $name ($((end - start)) c, журнал: $log)")
		rc=1
	fi
}

echo "== ПОЛНЫЙ прогон cterm (SPEC Q3)"
echo "   бинарник: $bin"
echo "   журналы:  $logs"
echo

# 1. Юнит-тесты и сборка.
stage_unit() {
	cd "$root" || return 1
	go vet ./pkg/vt/ ./pkg/fyneterm/ ./ || return 1
	go vet -tags gui ./cmd/cterm/ || return 1
	go test -race ./pkg/vt/ ./pkg/fyneterm/ ./ || return 1
	# GUI-тесты приложения: матрица кнопок окна настроек (SPEC U2,
	# doc/ai/UI-TESTING.txt п.7) - в постоянном цикле проверок.
	go test -tags gui ./cmd/cterm/ || return 1
	CGO_ENABLED=1 go build -tags gui -o "$bin" ./cmd/cterm
}
run_stage "unit+race+build" stage_unit

# 2. Вкладки, окно настроек, заголовки.
stage_tabs() {
	CTERM_BIN="$bin" bash "$here/tabs-window.sh"
}
run_stage "tabs/settings/window" stage_tabs

# 2a. F11: признак fullscreen отдельно, геометрия до разворота (баг 0057).
stage_fullscreen() {
	CTERM_BIN="$bin" bash "$here/fullscreen.sh"
}
run_stage "fullscreen/F11" stage_fullscreen

# 2b. Плитки: режимы tabs<->tiles, границы, сплит, восстановление (U4).
stage_tiles() {
	CTERM_BIN="$bin" bash "$here/tiles.sh"
}
run_stage "tiles/modes/restore" stage_tiles

# 2e. Мобильная клавиатура видна при сохранённом key-scale и после
# изменения высоты клавиш (баг 0079, баг 0079).
stage_osk_state() {
	CTERM_BIN="$bin" bash "$here/osk-state.sh"
}
run_stage "osk/state/key-scale" stage_osk_state

# 2g. Отчёт мыши: протяжка→колесо (drag→wheel), motion 1002/1003,
# alternate scroll (план 0063).
stage_mouse_report() {
	CTERM_BIN="$bin" bash "$here/mouse-report.sh"
}
run_stage "mouse/report/drag" stage_mouse_report

# 2h. Подложка при развороте окна на весь экран (U-106, баг 0241).
stage_wallpaper_maximize() {
	CTERM_BIN="$bin" bash "$here/wallpaper-maximize.sh"
}
run_stage "wallpaper/maximize" stage_wallpaper_maximize

# 2g. Выделение при прокрутке/перерисовке (баг 0240): в vim
# (alternate screen, mouse=a) выделение снимается, когда программа
# перерисовала текст под ним; до прокрутки подсветка видна.
stage_selection_scroll() {
	CTERM_BIN="$bin" bash "$here/selection-scroll.sh"
}
run_stage "selection/scroll/vim" stage_selection_scroll

# 2f. Протяжка-прокрутка в мобильном режиме (U-95, план 0062).
stage_touch_scroll() {
	CTERM_BIN="$bin" bash "$here/touch-scroll.sh"
}
run_stage "touch/drag-scroll" stage_touch_scroll

# 2g. Ручка высоты OSK и старт клавиатуры в --mobile (баги 0192/0193).
stage_osk_drag() {
	CTERM_BIN="$bin" bash "$here/osk-drag.sh"
}
run_stage "osk/handle+mobile-start" stage_osk_drag

# 2c. Выход процесса в одной вкладке не закрывает приложение (баг 0064).
stage_tab_exit() {
	CTERM_BIN="$bin" bash "$here/tab-exit.sh"
}
run_stage "tab-exit/single" stage_tab_exit

# 2i. Закрытие окна: подтверждение, потеря окна, SIGKILL только вышедшим
# (баг 0021, SPEC U3 п.8).
stage_close_window() {
	CTERM_BIN="$bin" bash "$here/close-window.sh"
}
run_stage "close window/confirm" stage_close_window

# 2j. Ctrl+D в плитке закрывает только её (баг 0023).
stage_tile_exit() {
	CTERM_BIN="$bin" bash "$here/tile-exit-cascade.sh"
}
run_stage "tile-exit/cascade" stage_tile_exit

# 2k. Новая вкладка/плитка: рабочий каталог активного листа (баг 0220) и
# оболочка вместо повторения команды первого листа (баг 0024).
stage_new_tab_workdir() {
	CTERM_BIN="$bin" bash "$here/new-tab-workdir.sh"
}
run_stage "new-tab/workdir" stage_new_tab_workdir

stage_new_tab_shell() {
	CTERM_BIN="$bin" bash "$here/new-tab-shell.sh"
}
run_stage "new-tab/shell" stage_new_tab_shell

# 2l. Новая вкладка показывает строку приглашения (баг 0026): гонку ловит
# юнит-тест pkg/fyneterm/first_frame_test.go, стенд - дымовая проверка на
# настоящих pty/оболочке/драйвере Fyne.
stage_new_tab_prompt() {
	CTERM_BIN="$bin" bash "$here/new-tab-prompt.sh"
}
run_stage "new-tab/prompt" stage_new_tab_prompt

# 3. Коридорные прогоны.
stage_corridor() {
	CTERM_BIN="$bin" CORRIDOR_DIR="$logs/shots" bash "$here/corridor.sh"
}
run_stage "corridor (8 programs)" stage_corridor

# 3b. Базовые сценарии эмулятора по снимку окна (баг 0164): Ctrl+L и
# выход из mc не оставляют старых клеток.
stage_basics() {
	CTERM_BIN="$bin" CORRIDOR_DIR="$logs/shots-basics" \
		bash "$here/term-basics.sh"
}
run_stage "term basics (clear/mc)" stage_basics

# 4. HiDPI: тот же коридор с масштабом Fyne 1.4.
if [ "$do_hidpi" != "0" ]; then
	stage_hidpi() {
		CTERM_BIN="$bin" CORRIDOR_SCALE=1.4 \
			CORRIDOR_DIR="$logs/shots-hidpi" \
			bash "$here/corridor.sh" bash htop
	}
	run_stage "hidpi (FYNE_SCALE=1.4)" stage_hidpi
fi

# 5. Стресс на тяжёлом выводе (долго: ~3-5 минут).
if [ "$do_stress" != "0" ]; then
	stage_stress() {
		CTERM_BIN="$bin" bash "$root/stress-find.sh" "find /"
	}
	run_stage "stress find /" stage_stress
fi

echo
echo "== ИТОГ"
for r in "${results[@]}"; do
	echo "   $r"
done
if [ "$rc" -eq 0 ]; then
	echo "OK: полный прогон прошёл (журналы и снимки: $logs)"
else
	echo "FAIL: есть падения (журналы: $logs)"
fi
exit "$rc"

