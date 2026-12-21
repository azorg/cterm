// File: "reset.go"

package cterm

/*
Сброс настроек к состоянию «как после установки» (--reset).

Установщик не создаёт файлов настройки cterm: он кладёт только
бинарник и документацию, а умолчания берутся из встроенной конфигурации
(cterm.DefaultConfig). Поэтому «исходное состояние» - это ОТСУТСТВИЕ
файлов конфигурации и состояния окна: --reset удаляет их, и следующий
запуск начинает с умолчаний.

Что удаляется:
  - файл конфигурации, который прочитало бы приложение (--config,
    CTERM_CONFIG или путь по умолчанию), и его резервная копия .bak;
  - файлы конфигурации cterm.yaml/cterm.json в каталогах поиска
    (ConfigDirs: пользовательский каталог, XDG_CONFIG_DIRS, /etc) -
    иначе после сброса продолжала бы действовать системная или
    пользовательская настройка;
  - файл состояния окна (CTERM_STATE или window.yaml в каталоге
    состояния), его устаревшее расположение в каталоге конфигурации и
    недописанные временные файлы window-*.yaml;
  - файл состояния экранной клавиатуры osk.json (cterm.OSKStatePath) и
    недописанные osk-*.json; темы и журналы не трогаются.

НЕ удаляются каталог тем (~/.config/cterm/themes) и сами темы: это
пользовательские данные, а не настройки (SPEC W5/Q1). Не трогаются также
журналы.

Файлы, которые нельзя удалить (нет прав на системный каталог), дают
предупреждение, но сброс продолжается; если остался действующий файл
конфигурации, сброс завершается ошибкой (fail-closed: пользователь должен
узнать, что настройки не сброшены).
*/

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// ResetResult - что удалил --reset.
type ResetResult struct {
	// Removed - удалённые файлы (в порядке обхода, без повторов).
	Removed []string
	// Warnings - файлы, которые удалить не удалось (нет прав): сброс
	// продолжается, действующий файл конфигурации проверяется отдельно.
	Warnings []string
}

// Empty сообщает, что удалять было нечего.
func (r ResetResult) Empty() bool { return len(r.Removed) == 0 }

// ResetTargets возвращает пути, которые удаляет --reset.
//
// cfgPath - действующий файл конфигурации (пустой - путь по умолчанию),
// statePath - файл состояния окна (StatePath), extraDirs - каталоги из
// --config-dir (если заданы). Темы не входят в список.
func ResetTargets(cfgPath, statePath string, extraDirs ...string) []string {
	seen := make(map[string]bool)
	var out []string
	add := func(p string) {
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		out = append(out, p)
	}
	// Действующий файл и его резервная копия (--mkconf --backup).
	add(cfgPath)
	if cfgPath != "" {
		add(cfgPath + ".bak")
	}
	// Файлы конфигурации в каталогах поиска: приложение читает первый
	// найденный, но после сброса не должен остаться ни один.
	dirs := append(append([]string(nil), extraDirs...), ConfigDirs()...)
	for _, dir := range dirs {
		for _, name := range []string{
			AppName + ".yaml", AppName + ".json",
			AppName + ".yaml.bak", AppName + ".json.bak",
		} {
			add(filepath.Join(dir, name))
		}
	}
	// Состояние экранной клавиатуры: --reset обязан убрать и его, иначе
	// язык/размер клавиш/видимость переживут сброс (замечание 2026.11.25).
	add(OSKStatePath())
	if statePath != "" {
		// При CTERM_STATE каталог окна может отличаться от stateDir;
		// убираем и соседний osk.json, если он там есть.
		add(filepath.Join(filepath.Dir(statePath), "osk.json"))
	}
	for _, p := range []string{OSKStatePath(),
		filepath.Join(filepath.Dir(statePath), "osk.json")} {
		if p == "" || p == "osk.json" {
			continue
		}
		if left, err := filepath.Glob(filepath.Join(
			filepath.Dir(p), "osk-*.json")); err == nil {
			for _, q := range left {
				add(q)
			}
		}
	}
	// Файл состояния окна.
	add(statePath)
	// Устаревшее расположение состояния (старые версии писали window.yaml
	// в каталог конфигурации).
	if dir := configDir(); dir != "" {
		add(filepath.Join(dir, "window.yaml"))
	}
	// Недописанные временные файлы атомарной записи состояния
	// (SaveState: window-*.yaml рядом с файлом состояния).
	if statePath != "" {
		if left, err := filepath.Glob(filepath.Join(
			filepath.Dir(statePath), "window-*.yaml")); err == nil {
			for _, p := range left {
				add(p)
			}
		}
	}
	return out
}

// Reset удаляет файлы конфигурации и состояния окна (--reset).
//
// Файлы, которых нет, пропускаются: сброс на чистой системе - не ошибка
// (удалять нечего). Ошибка прав на отдельный файл - предупреждение;
// ошибки ввода-вывода возвращаются. После удаления проверяется, что
// действующий файл конфигурации действительно исчез (fail-closed).
func Reset(cfgPath, statePath string, extraDirs ...string) (ResetResult, error) {
	var res ResetResult
	for _, p := range ResetTargets(cfgPath, statePath, extraDirs...) {
		if stateEUID() == 0 {
			if perr := checkParentsNoSymlink(p, 0); perr != nil {
				return res, fmt.Errorf("%s: reset path %q: %w", ProgName, p, perr)
			}
		}
		err := os.Remove(p)
		switch {
		case err == nil:
			res.Removed = append(res.Removed, p)
		case errors.Is(err, os.ErrNotExist):
			// Нет файла - сбрасывать нечего.
		case errors.Is(err, os.ErrPermission):
			res.Warnings = append(res.Warnings,
				fmt.Sprintf("%s: %v", p, err))
		default:
			return res, fmt.Errorf("%s: remove %q: %w", ProgName, p, err)
		}
	}
	// Fail-closed: действующий файл конфигурации обязан исчезнуть, иначе
	// следующий запуск снова прочитает прежние настройки.
	if cfgPath != "" {
		if _, err := os.Stat(cfgPath); err == nil {
			return res, fmt.Errorf("%s: config %q still exists after reset",
				ProgName, cfgPath)
		} else if !errors.Is(err, os.ErrNotExist) {
			return res, fmt.Errorf("%s: stat config %q: %w",
				ProgName, cfgPath, err)
		}
	}
	sort.Strings(res.Removed)
	return res, nil
}

// resetSettings выполняет --reset: удаляет файлы конфигурации и
// состояния окна и сообщает результат.
//
// Действие выполняется ДО чтения конфигурации (вызывается из Setup):
// сброс должен работать и тогда, когда файл конфигурации повреждён и
// обычный запуск из-за него завершается ошибкой. GUI не запускается -
// сброс это отдельное действие (как --mkconf); следующий запуск начнётся
// с умолчаний, «как после установки».
func resetSettings(fl *Flags) (*App, error) {
	if fl == nil {
		return nil, fmt.Errorf("%w: nil flags", ErrUsage)
	}
	var extra []string
	if fl.ConfigDirs != "" {
		extra = splitCSV(fl.ConfigDirs)
	}
	res, err := Reset(fl.ResolveConfigPath(), StatePath(), extra...)
	for _, w := range res.Warnings {
		fmt.Fprintf(os.Stderr, "%s: warning: %s\n", ProgName, CleanText(w))
	}
	if err != nil {
		return nil, err
	}
	if !fl.Quiet {
		for _, p := range res.Removed {
			fmt.Printf("%s: removed %s\n", ProgName, p)
		}
		if res.Empty() {
			fmt.Printf("%s: nothing to reset (no config or state files)\n",
				ProgName)
		} else {
			fmt.Printf("%s: settings reset to defaults (themes are kept)\n",
				ProgName)
		}
	}
	return &App{Done: true}, nil
}

// EOF: "reset.go"
