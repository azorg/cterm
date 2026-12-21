// File: "tabtitle.go"

/*
Package tabtitle - подпись вкладки и плитки терминала (SPEC U3 п.7)

Пакет - чистая логика без графики и без ОС: режим подписи (ключ
tabs.title-mode), приоритет источников заголовка и необязательный префикс
номера («2 · htop»). Его используют контейнеры вкладок и плиток
(pkg/fyneterm) и приложение cterm (разбор конфигурации, окно настроек).

Источники заголовка (по убыванию важности в режиме Auto):
 1. переименование пользователем (контекстное меню вкладки);
 2. OSC 0/2 от программы - «vim file.go», «ssh host», «π -legacy-project»;
 3. имя foreground-процесса - «htop», «mc», «bash»;
 4. имя рабочего каталога - «~/legacy-project»;
 5. номер вкладки - «Tab 2» (только когда не известно ничего).

Режимы osc|program|cwd|number фиксируют ОДИН источник: на планшете подпись
не «прыгает» при запуске программ, а экранная клавиатура не меняет
ширину панели на каждом cd.

Почему не в pkg/fyneterm: там всё тянет Fyne и cgo, а правила подписи
нужны и приложению, и тестам без графики (пакет собирается на любой
платформе).
*/
package tabtitle

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Mode - режим подписи вкладки (значение ключа tabs.title-mode).
type Mode string

// Режимы подписи. Пустое значение конфигурации означает Auto.
const (
	// Auto - по умолчанию: OSC > программа > каталог > номер.
	Auto Mode = "auto"

	// OSC - только заголовок программы (OSC 0/2), иначе номер.
	OSC Mode = "osc"

	// Program - только имя foreground-процесса, иначе номер.
	Program Mode = "program"

	// Cwd - только имя рабочего каталога, иначе номер.
	Cwd Mode = "cwd"

	// Number - только номер вкладки («Tab N»).
	Number Mode = "number"
)

// Modes - все допустимые режимы в порядке для окна настроек и справки.
var Modes = []Mode{Auto, OSC, Program, Cwd, Number}

// ErrBadMode - неизвестный режим подписи.
var ErrBadMode = errors.New("tabtitle: bad title mode")

// Parse разбирает значение tabs.title-mode.
//
// Пустая строка - Auto (ключ не задан); регистр и пробелы по краям не
// важны. Неизвестное значение - ErrBadMode: конфигурацию с опечаткой
// отвергает Validate, а не «молча показывает номер».
func Parse(s string) (Mode, error) {
	m := Mode(strings.ToLower(strings.TrimSpace(s)))
	switch m {
	case "", Auto:
		return Auto, nil
	case OSC, Program, Cwd, Number:
		return m, nil
	}
	return Auto, fmt.Errorf("%w: %q (want %s)", ErrBadMode, s,
		ModeList())
}

// ModeList перечисляет допустимые значения через запятую (для --help,
// окна настроек и текста ошибки).
func ModeList() string {
	names := make([]string, len(Modes))
	for i, m := range Modes {
		names[i] = string(m)
	}
	return strings.Join(names, "|")
}

// Parts - известные источники заголовка одной вкладки (плитки).
//
// Пустое поле означает «источник не известен»: например, Program пуст,
// пока foreground-процесс ещё не определён, а Dir - если платформа не
// отдаёт рабочий каталог.
type Parts struct {
	// Manual - заголовок, заданный пользователем (переименование).
	Manual string

	// OSC - заголовок от программы (OSC 0/2).
	OSC string

	// Program - имя foreground-процесса (comm).
	Program string

	// Dir - рабочий каталог foreground-процесса (полный путь).
	Dir string

	// Default - запасной текст, когда не известно ничего («Tab 2»).
	Default string

	// Number - номер вкладки (1..N) для префикса; 0 - номера нет.
	Number int
}

// Resolve возвращает видимую подпись вкладки (плитки).
//
// Переименование пользователем важнее любого режима: выбранный вручную
// заголовок не должен исчезать при cd или запуске программы. Префикс
// номера (numberPrefix) добавляется к НЕПУСТОЙ подписи - и вычисленной по
// режиму, и заданной вручную (номер - постоянная часть подписи, SPEC U3,
// решение 16.18: он держит подсказку Super+1..9). Запасной текст Default
// префикса не получает: «Tab 3» номер уже содержит.
//
// Возвращает пустую строку, если источников нет и Default пуст: плитка
// без подписи (номера плиток рисуются отдельно, SPEC U9).
func Resolve(mode Mode, p Parts, numberPrefix bool) string {
	clean := func(s string) string {
		if s == "" {
			return ""
		}
		var b strings.Builder
		for _, r := range s {
			if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) ||
				r == 0x2028 || r == 0x2029 ||
				(r >= 0xe0000 && r <= 0xe007f) {
				continue
			}
			b.WriteRune(r)
		}
		return strings.TrimSpace(b.String())
	}
	p.Manual = clean(p.Manual)
	p.OSC = clean(p.OSC)
	p.Program = clean(p.Program)
	p.Dir = clean(p.Dir)
	p.Default = clean(p.Default)
	if p.Manual != "" {
		return withNumber(p.Manual, p.Number, numberPrefix)
	}
	title := source(mode, p)
	if title == "" {
		return p.Default
	}
	return withNumber(title, p.Number, numberPrefix)
}

// withNumber добавляет номер префиксом к подписи («2 · htop»).
//
// Номер неизвестен (0) или выключен - подпись не меняется.
func withNumber(title string, number int, on bool) string {
	if !on || number <= 0 || title == "" {
		return title
	}
	return strconv.Itoa(number) + " · " + title
}

// source возвращает подпись из источника, выбранного режимом.
func source(mode Mode, p Parts) string {
	switch mode {
	case OSC:
		return p.OSC
	case Program:
		return p.Program
	case Cwd:
		return BaseName(p.Dir)
	case Number:
		return ""
	default: // Auto
		if p.OSC != "" {
			return p.OSC
		}
		if p.Program != "" {
			return p.Program
		}
		return BaseName(p.Dir)
	}
}

// BaseName возвращает последний элемент пути каталога ("" - пустой путь).
//
// «/» и «~» остаются собой: домаший каталог в подписи читается как «~»,
// а не как пустая строка.
func BaseName(dir string) string {
	switch dir {
	case "", "/", "~":
		return dir
	}
	end := len(dir)
	for end > 0 && dir[end-1] == '/' {
		end--
	}
	start := end
	for start > 0 && dir[start-1] != '/' {
		start--
	}
	return dir[start:end]
}

// EOF: "tabtitle.go"
