// File: "layout.go"

package fyneosk

import (
	"embed"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	yaml "go.yaml.in/yaml/v3"
)

// Раскладки как ДАННЫЕ (R27/R28): YAML-файлы layouts/*.yaml встраиваются в
// бинарник. rows.top — общий верхний ряд (инвариант), rows.views.* —
// содержательные ряды геометрии/слоя с ПОСЛЕДНИМ (нижним) рядом, который
// принадлежит раскладке, rows.collapsed — свёрнутый ряд. Одна строка =
// один ряд; токены разделены пробелами (количество незначаще). Подробная
// документация формата — в шапке layouts/en.yaml и layouts/ru.yaml.

//go:embed layouts/*.yaml
var layoutsFS embed.FS

// AltSpec - альтернативный символ клавиши (заготовка; в YAML-раскладках
// встроенных языков не используется).
type AltSpec struct {
	T string
	O string
}

// KeySpec - клавиша раскладки.
//
//	T/S/O — надпись, Shift-надпись и вводимый символ для простых клавиш;
//	Act   — действие (escape/tab/ctrl/raw/fkey/...), если клавиша не символ;
//	Code  — код для Act=raw (Ctrl+C=3 и т.п.);
//	N     — номер для Act=fkey (F1..F12);
//	W     — вес/ширина (Space 3.2, Enter 1.5; 0 = 1);
//	Fixed — символ не зависит от Shift (?123 и Fn);
//	Icon  — векторная иконка вместо надписи (backspace).
type KeySpec struct {
	T         string
	S         string
	O         string
	Act       string
	Code      int
	N         int
	W         float32
	HasWeight bool
	Stretch   bool
	Fixed     bool
	Icon      string
	Alt       *AltSpec
}

// LayoutView - содержательные ряды одной геометрии/слоя сверху вниз.
// Верхний терминальный ряд общий (Layout.Top), последний ряд — нижний,
// он принадлежит раскладке.
type LayoutView struct {
	Letters [][]KeySpec
	Symbols [][]KeySpec
	Fn      [][]KeySpec
}

// Layout - одна языковая раскладка целиком. Все ряды — данные (R27).
type Layout struct {
	ID       string
	Name     string
	Locales  []string
	Priority int

	// Top — общий верхний терминальный ряд (инвариант).
	Top []KeySpec
	// Views: portrait-full, portrait-compact, landscape-full,
	// landscape-compact. В каждом — содержательные ряды с нижним.
	Views     map[string]LayoutView
	Collapsed []KeySpec
	// Translations — подписи на экране для канонических имён клавиш
	// (Space, Hide, Enter, ...). В rows всегда английские имена.
	Translations map[string]string
}

// viewNames - обязательные геометрии.
var viewNames = []string{"portrait-full", "portrait-compact", "landscape-full", "landscape-compact"}

// maxRowKeys - жёсткий предел числа клавиш в ряду (R21): 12 в альбоме,
// 10/11 в портрете (портретные пределы проверяются тестом раскладки).
const maxRowKeys = 12

// yamlLayout - структура YAML-файла: метаданные + rows.
type yamlView struct {
	Letters string `yaml:"letters"`
	Symbols string `yaml:"symbols"`
	Fn      string `yaml:"fn"`
}

type yamlLayout struct {
	ID           string            `yaml:"id"`
	Name         string            `yaml:"name"`
	Locales      []string          `yaml:"locales"`
	Priority     int               `yaml:"priority"`
	Translations map[string]string `yaml:"translations"`
	Rows         struct {
		Top       string              `yaml:"top"`
		Views     map[string]yamlView `yaml:"views"`
		Collapsed string              `yaml:"collapsed"`
	} `yaml:"rows"`
}

// LoadLayouts читает встроенные YAML-раскладки, проверяет и возвращает их.
func LoadLayouts() ([]Layout, error) {
	entries, err := layoutsFS.ReadDir("layouts")
	if err != nil {
		return nil, err
	}
	var out []Layout
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".yaml") {
			continue
		}
		b, err := layoutsFS.ReadFile("layouts/" + name)
		if err != nil {
			return nil, err
		}
		var yl yamlLayout
		if err := yaml.Unmarshal(b, &yl); err != nil {
			return nil, fmt.Errorf("раскладка %s: %w", name, err)
		}
		l, err := buildLayout(yl)
		if err != nil {
			return nil, fmt.Errorf("раскладка %s: %w", name, err)
		}
		if err := Validate(l); err != nil {
			return nil, fmt.Errorf("раскладка %s: %w", name, err)
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("нет встроенных раскладок")
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	hasEN := false
	for _, l := range out {
		if l.ID == "en" {
			hasEN = true
		}
	}
	if !hasEN {
		return nil, fmt.Errorf("нет раскладки en (fallback)")
	}
	return out, nil
}

func buildLayout(yl yamlLayout) (Layout, error) {
	l := Layout{ID: yl.ID, Name: yl.Name, Locales: yl.Locales, Priority: yl.Priority,
		Views: make(map[string]LayoutView, len(viewNames)), Translations: yl.Translations}
	var err error
	if l.Top, err = parseRows(yl.Rows.Top, true); err != nil {
		return l, fmt.Errorf("top: %w", err)
	}
	for _, name := range viewNames {
		yv, ok := yl.Rows.Views[name]
		if !ok {
			return l, fmt.Errorf("missing view %q", name)
		}
		letters, err := parseRowBlock(yv.Letters, false)
		if err != nil {
			return l, fmt.Errorf("%s.letters: %w", name, err)
		}
		symbols, err := parseRowBlock(yv.Symbols, true)
		if err != nil {
			return l, fmt.Errorf("%s.symbols: %w", name, err)
		}
		fn, err := parseRowBlock(yv.Fn, true)
		if err != nil {
			return l, fmt.Errorf("%s.fn: %w", name, err)
		}
		l.Views[name] = LayoutView{Letters: letters, Symbols: symbols, Fn: fn}
	}
	if l.Collapsed, err = parseRows(yl.Rows.Collapsed, true); err != nil {
		return l, fmt.Errorf("collapsed: %w", err)
	}
	return l, nil
}

// parseRowBlock разбирает блок: каждая непустая строка — ряд.
func parseRowBlock(text string, fixed bool) ([][]KeySpec, error) {
	var out [][]KeySpec
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		row, err := parseRows(line, fixed)
		if err != nil {
			return nil, fmt.Errorf("ряд %d: %w", i+1, err)
		}
		out = append(out, row)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("пустой блок")
	}
	return out, nil
}

// parseRows разбирает один ряд: токены через пробелы, пробелы незначащие.
func parseRows(text string, fixed bool) ([]KeySpec, error) {
	fields := strings.Fields(text)
	out := make([]KeySpec, 0, len(fields))
	for _, tok := range fields {
		sp, err := parseToken(tok, fixed)
		if err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("пустой ряд")
	}
	return out, nil
}

// parseToken разбирает один токен: `q`, `1/!`, `{Ctrl+C}`, `{Space:3.2}`.
func parseToken(tok string, fixed bool) (KeySpec, error) {
	raw := tok
	weight := float32(0)
	name := tok
	braced := strings.HasPrefix(tok, "{") && strings.HasSuffix(tok, "}") && len(tok) > 2
	if braced {
		name = tok[1 : len(tok)-1]
	}
	// Вес: {Space:3.2} или просто Space:3.2; имена — ignorecase.
	if i := strings.LastIndex(name, ":"); i > 0 {
		suffix := name[i+1:]
		switch {
		case strings.EqualFold(suffix, "stretch"), strings.EqualFold(suffix, "grow"):
			// Клавиша растягивается на остаток ряда (обычно Space).
			name = name[:i]
			if sp, ok := namedKey(name, 0); ok {
				sp.Stretch = true
				return sp, nil
			}
			return KeySpec{}, fmt.Errorf("неизвестный токен %q", raw)
		default:
			if v, err := strconv.ParseFloat(suffix, 32); err == nil {
				weight = float32(v)
				name = name[:i]
			}
		}
	}
	// Общепринятая caret-нотация управляющих кодов: ^C, ^[ , ^\, ^?.
	if !braced && strings.HasPrefix(name, "^") && len(name) >= 2 {
		r := []rune(name[1:])
		if len(r) == 1 {
			if code, ok := ctrlCode(r[0]); ok {
				ch := r[0]
				if ch >= 'a' && ch <= 'z' {
					ch = ch - 'a' + 'A'
				}
				return KeySpec{T: "Ctrl+" + string(ch), Act: "raw", Code: int(code)}, nil
			}
		}
	}
	// Действия/модификаторы по имени (в т.ч. локализованные Hide/Скрыть).
	if sp, ok := namedKey(name, weight); ok {
		sp.HasWeight = weight > 0
		return sp, nil
	}
	// Явная Shift-пара: 1/!, ,/ < (пробелов внутри нет).
	if i := strings.Index(tok, "/"); i > 0 && i < len(tok)-1 && !strings.HasPrefix(tok, "{") {
		left, right := tok[:i], tok[i+1:]
		if utf8.RuneCountInString(left) == 1 && utf8.RuneCountInString(right) == 1 {
			return KeySpec{T: left, S: right, O: left, Fixed: fixed}, nil
		}
	}
	// Обычная клавиша-символ (в т.ч. одиночные { и }).
	if utf8.RuneCountInString(tok) == 1 {
		return KeySpec{T: tok, O: tok, Fixed: fixed}, nil
	}
	return KeySpec{}, fmt.Errorf("неизвестный токен %q", raw)
}

// namedKey распознаёт именованные клавиши/действия.
func namedKey(name string, w float32) (KeySpec, bool) {
	n := strings.ToLower(name)
	sp := KeySpec{T: name, W: w}
	switch n {
	case "esc", "escape":
		sp.Act = "escape"
		sp.T = "Esc"
	case "tab":
		sp.Act = "tab"
		sp.T = "Tab"
	case "ctrl":
		sp.Act = "ctrl"
		sp.T = "Ctrl"
	case "alt":
		sp.Act = "alt"
		sp.T = "Alt"
	case "shift":
		sp.Act = "shift"
		sp.T = "Shift"
	case "fn":
		sp.Act = "fn"
		sp.T = "Fn"
	case "del", "delete":
		sp.Act = "delete"
		sp.T = "Del"
	case "ins", "insert":
		sp.Act = "insert"
		sp.T = "Ins"
	case "home":
		sp.Act = "home"
		sp.T = "Home"
	case "end":
		sp.Act = "end"
		sp.T = "End"
	case "pgup", "pageup":
		sp.Act = "pageup"
		sp.T = "PgUp"
	case "pgdn", "pagedown":
		sp.Act = "pagedown"
		sp.T = "PgDn"
	case "bksp", "backspace":
		sp.Act = "backspace"
		sp.T = ""
		sp.Icon = "backspace"
	case "hide", "скрыть":
		sp.Act = "hide"
		sp.T = "Hide"
	case "enter", "ввод":
		sp.Act = "enter"
		sp.T = "Enter"
	case "space", "пробел":
		sp.Act = "space"
		sp.T = "Space"
	case "lang":
		sp.Act = "lang"
		sp.T = ""
	case "?123", "abc", "symbols":
		sp.Act = "symbols"
		sp.T = "?123"
	case "expand", "▴":
		sp.Act = "expand"
		sp.T = "▴"
	case "←":
		sp.Act, sp.T = "left", "←"
	case "→":
		sp.Act, sp.T = "right", "→"
	case "↑":
		sp.Act, sp.T = "up", "↑"
	case "↓":
		sp.Act, sp.T = "down", "↓"
	default:
		if strings.HasPrefix(n, "ctrl+") && len(n) == 6 {
			r := rune(n[5])
			if code, ok := ctrlCode(r); ok {
				sp.Act, sp.Code, sp.T = "raw", int(code), name
				sp.W = w
				return sp, true
			}
		}
		if strings.HasPrefix(n, "f") {
			if num, err := strconv.Atoi(n[1:]); err == nil && num >= 1 && num <= 12 {
				sp.Act, sp.N, sp.T = "fkey", num, "F"+strconv.Itoa(num)
				return sp, true
			}
		}
		return KeySpec{}, false
	}
	return sp, true
}

// Validate проверяет раскладку (R28): обязательные блоки, пределы рядов,
// наличие ключевых символов/клавиш в Fn.
func Validate(l Layout) error {
	if strings.TrimSpace(l.ID) == "" {
		return fmt.Errorf("empty id")
	}
	if strings.TrimSpace(l.Name) == "" {
		return fmt.Errorf("empty name")
	}
	if len(l.Locales) == 0 {
		return fmt.Errorf("empty locales")
	}
	if len(l.Top) == 0 {
		return fmt.Errorf("top is empty")
	}
	if len(l.Top) > maxRowKeys {
		return fmt.Errorf("top: %d keys (max %d)", len(l.Top), maxRowKeys)
	}
	for _, vn := range viewNames {
		view, ok := l.Views[vn]
		if !ok {
			return fmt.Errorf("missing view %q", vn)
		}
		blocks := map[string][][]KeySpec{
			"letters": view.Letters, "symbols": view.Symbols, "fn": view.Fn,
		}
		for name, rows := range blocks {
			if len(rows) == 0 {
				return fmt.Errorf("%s.%s is empty", vn, name)
			}
			for i, row := range rows {
				if len(row) == 0 {
					return fmt.Errorf("%s.%s row %d is empty", vn, name, i+1)
				}
				if len(row) > maxRowKeys {
					return fmt.Errorf("%s.%s row %d: %d keys (max %d)",
						vn, name, i+1, len(row), maxRowKeys)
				}
				stretch := 0
				for j, k := range row {
					if k.Act == "" && k.T == "" && k.O == "" && k.Icon == "" {
						return fmt.Errorf("%s.%s row %d key %d is empty",
							vn, name, i+1, j+1)
					}
					if k.Stretch {
						stretch++
					}
				}
				if stretch > 1 {
					return fmt.Errorf("%s.%s row %d: more than one stretch key",
						vn, name, i+1)
				}
			}
		}
	}
	if len(l.Collapsed) == 0 {
		return fmt.Errorf("collapsed is empty")
	}
	if len(l.Collapsed) > maxRowKeys {
		return fmt.Errorf("collapsed: %d keys (max %d)", len(l.Collapsed), maxRowKeys)
	}
	for _, vn := range viewNames {
		for _, need := range []string{"~", "<", ">", "/", "\\", "Ins", "Ctrl+\\"} {
			if !rowsHave(l.Views[vn].Fn, need) {
				return fmt.Errorf("%s.fn: missing %q", vn, need)
			}
		}
	}
	return nil
}

func rowsHave(rows [][]KeySpec, label string) bool {
	for _, row := range rows {
		for _, k := range row {
			if k.T == label {
				return true
			}
		}
	}
	return false
}

// LocaleLayoutIDs выбирает коды раскладок для локали: LC_ALL → LC_CTYPE →
// LANG, без `.UTF-8`/`@mod`; точное совпадение, затем язык без региона;
// английская добавляется всегда (R25).
func LocaleLayoutIDs(locale string) []string {
	all, err := LoadLayouts()
	if err != nil {
		return []string{"en"}
	}
	return localeIDs(locale, all)
}

func localeIDs(locale string, all []Layout) []string {
	norm := normalizeLocale(locale)
	type hit struct {
		id       string
		priority int
	}
	var hits []hit
	for _, l := range all {
		for _, loc := range l.Locales {
			if loc == norm || loc == languageOf(norm) {
				hits = append(hits, hit{l.ID, l.Priority})
				break
			}
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].priority != hits[j].priority {
			return hits[i].priority > hits[j].priority
		}
		return hits[i].id < hits[j].id
	})
	out := make([]string, 0, len(hits)+1)
	seen := map[string]bool{}
	for _, h := range hits {
		if !seen[h.id] {
			out = append(out, h.id)
			seen[h.id] = true
		}
	}
	if !seen["en"] {
		out = append(out, "en")
	}
	if len(out) == 0 {
		out = []string{"en"}
	}
	return out
}

func languageOf(loc string) string {
	if i := strings.IndexAny(loc, "_@."); i > 0 {
		return loc[:i]
	}
	return loc
}

// normalizeLocale приводит локаль к виду ru_RU: убирает кодировку/модификатор.
func normalizeLocale(locale string) string {
	if locale == "" {
		for _, env := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
			if v := os.Getenv(env); v != "" && v != "C" && v != "POSIX" {
				locale = v
				break
			}
		}
	}
	if i := strings.IndexAny(locale, ".@"); i > 0 {
		locale = locale[:i]
	}
	return locale
}

// SelectLayouts возвращает раскладки для локали в порядке показа и индекс
// первой (первая — из локали; английская — запасная).
func SelectLayouts(locale string, all []Layout) ([]Layout, int) {
	byID := make(map[string]Layout, len(all))
	for _, l := range all {
		byID[l.ID] = l
	}
	var out []Layout
	for _, id := range localeIDs(locale, all) {
		if l, ok := byID[id]; ok {
			out = append(out, l)
		}
	}
	if len(out) == 0 {
		out = all
	}
	return out, 0
}

// EOF: "layout.go"
