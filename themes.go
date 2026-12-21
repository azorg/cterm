// File: "themes.go"

package cterm

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/azorg/cterm/pkg/vt"
)

// ThemeSlot - одно поле цвета в редакторе темы (вкладка «Цвета», SPEC U2).
//
// Редактор меняет цвета ТЕМЫ, а не конфигурации: результат сохраняется
// отдельным YAML-файлом в каталоге пользовательских тем, а в cterm.yaml
// попадает только имя/путь темы.
type ThemeSlot struct {
	// Key - идентификатор поля ("background", "normal.0", ...).
	Key string

	// Label - подпись (английский, SPEC Q7).
	Label string

	// Get возвращает цвет из темы.
	Get func(th *vt.Theme) color.RGBA

	// Set записывает цвет в тему.
	Set func(th *vt.Theme, c color.RGBA)
}

// ThemeSlots возвращает поля редактора темы: фон, текст, курсор,
// выделение и 16 цветов ANSI (порядок - как в окне настроек).
func ThemeSlots() []ThemeSlot {
	ansiNames := []string{"Black", "Red", "Green", "Yellow", "Blue",
		"Magenta", "Cyan", "White"}
	out := []ThemeSlot{
		{
			Key: "background", Label: "Background",
			Get: func(th *vt.Theme) color.RGBA { return th.Background },
			Set: func(th *vt.Theme, c color.RGBA) { th.Background = c },
		},
		{
			Key: "foreground", Label: "Foreground",
			Get: func(th *vt.Theme) color.RGBA { return th.Foreground },
			Set: func(th *vt.Theme, c color.RGBA) { th.Foreground = c },
		},
		{
			Key: "cursor", Label: "Cursor",
			Get: func(th *vt.Theme) color.RGBA { return th.Cursor },
			Set: func(th *vt.Theme, c color.RGBA) { th.Cursor = c },
		},
		{
			Key: "selection", Label: "Selection",
			Get: func(th *vt.Theme) color.RGBA { return th.Selection },
			Set: func(th *vt.Theme, c color.RGBA) { th.Selection = c },
		},
	}
	for i, name := range ansiNames {
		i := i
		out = append(out, ThemeSlot{
			Key: "normal." + strconv.Itoa(i), Label: "Normal " + name,
			Get: func(th *vt.Theme) color.RGBA { return colorAt(th.Normal, i) },
			Set: func(th *vt.Theme, c color.RGBA) { setColorAt(&th.Normal, i, c) },
		})
	}
	for i, name := range ansiNames {
		i := i
		out = append(out, ThemeSlot{
			Key: "bright." + strconv.Itoa(i), Label: "Bright " + name,
			Get: func(th *vt.Theme) color.RGBA { return colorAt(th.Bright, i) },
			Set: func(th *vt.Theme, c color.RGBA) { setColorAt(&th.Bright, i, c) },
		})
	}
	return out
}

// colorAt возвращает цвет по индексу (нулевой - если палитра короче).
func colorAt(list []color.RGBA, i int) color.RGBA {
	if i < 0 || i >= len(list) {
		return color.RGBA{}
	}
	return list[i]
}

// setColorAt записывает цвет по индексу, дополняя палитру при
// необходимости (тема может прийти из файла без части цветов).
func setColorAt(list *[]color.RGBA, i int, c color.RGBA) {
	if i < 0 {
		return
	}
	for len(*list) <= i {
		*list = append(*list, color.RGBA{})
	}
	(*list)[i] = c
}

// ErrBadColor - строка цвета не разбирается.
var ErrBadColor = errors.New("cterm: bad color")

// FormatColor записывает цвет в виде #rrggbb или #rrggbbaa.
func FormatColor(c color.RGBA) string {
	if c.A == 0xff || c.A == 0 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

// ParseColor разбирает #rrggbb, #rrggbbaa или #rgb (регистр не важен).
func ParseColor(s string) (color.RGBA, error) {
	v := strings.TrimSpace(s)
	v = strings.TrimPrefix(v, "#")
	switch len(v) {
	case 3:
		// #abc -> #aabbcc
		v = string([]byte{v[0], v[0], v[1], v[1], v[2], v[2]})
	case 6, 8:
	default:
		return color.RGBA{}, fmt.Errorf("%w: %q", ErrBadColor, s)
	}
	n, err := strconv.ParseUint(v, 16, 32)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("%w: %q", ErrBadColor, s)
	}
	switch len(v) {
	case 6:
		return color.RGBA{
			R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 0xff,
		}, nil
	default:
		return color.RGBA{
			R: uint8(n >> 24), G: uint8(n >> 16), B: uint8(n >> 8),
			A: uint8(n),
		}, nil
	}
}

// ThemeNames возвращает имена доступных тем: встроенные и найденные в
// каталоге пользовательских тем (файлы *.yaml), без повторов, по
// алфавиту. Нужно выпадающему списку в окне настроек (SPEC U2 п.5).
func ThemeNames() []string {
	seen := make(map[string]bool)
	var out []string
	add := func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}
	for _, name := range vt.BuiltinThemeNames() {
		add(name)
	}
	if dir := ThemeDir(); dir != "" {
		entries, err := os.ReadDir(dir)
		if err == nil {
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				name := e.Name()
				if !strings.HasSuffix(strings.ToLower(name), ".yaml") {
					continue
				}
				add(strings.TrimSuffix(name, ".yaml"))
			}
		}
	}
	sort.Strings(out)
	return out
}

// ThemeDir возвращает каталог пользовательских тем.
func ThemeDir() string { return defaultThemeDir() }

// SaveTheme сохраняет тему в каталог пользовательских тем под именем
// name (без расширения) и возвращает путь файла.
//
// Файл пишется атомарно (temp + rename) с правами 0600: тема - часть
// конфигурации пользователя. После сохранения тема читается заново
// (Build/LoadTheme), чтобы в файл не попал несогласованный набор цветов.
func SaveTheme(name string, th vt.Theme) (string, error) {
	name = strings.TrimSpace(name)
	if err := validThemeName(name); err != nil {
		return "", err
	}
	dir := ThemeDir()
	if dir == "" {
		return "", fmt.Errorf("%w: no theme directory", ErrBadConfig)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("cterm: create theme dir %q: %w", dir, err)
	}
	out := th.Clone()
	out.Name = name
	return filepath.Join(dir, name+".yaml"),
		writeThemeFile(filepath.Join(dir, name+".yaml"), out, name)
}

// writeThemeFile записывает тему в файл: атомарно (temp + rename), с
// правами 0600 и проверкой «прочитали то же самое» (SPEC U2 п.5).
//
// name - имя темы в файле; пустое - оставить как есть.
func writeThemeFile(path string, th vt.Theme, name string) error {
	out := th
	if name != "" {
		out = th.Clone()
		out.Name = name
	}
	// Описание встроенной темы к пользовательской не относится: в файле
	// оно было бы ложью (тема изменена пользователем).
	if out.Description != "" {
		out.Description = "User theme"
	}
	if err := out.Build(); err != nil {
		return err
	}
	if err := checkParentsNoSymlink(path, os.Geteuid()); err != nil {
		return fmt.Errorf("cterm: theme path: %w", err)
	}
	if fi, lerr := os.Lstat(path); lerr == nil {
		if fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
			return fmt.Errorf("cterm: refusing to replace non-regular/symlink theme %q", path)
		}
	} else if !errors.Is(lerr, os.ErrNotExist) {
		return fmt.Errorf("cterm: theme path %q: %w", path, lerr)
	}
	data, err := vt.MarshalTheme(out)
	if err != nil {
		return fmt.Errorf("cterm: marshal theme: %w", err)
	}
	// Проверка «сохранили и прочитали то же самое»: битый YAML не должен
	// оказаться единственным экземпляром темы пользователя.
	if _, err := vt.LoadTheme(data); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "theme-*.yaml")
	if err != nil {
		return fmt.Errorf("cterm: write theme: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// Повторная проверка непосредственно перед rename (TOCTOU).
	if fi, lerr := os.Lstat(path); lerr == nil {
		if fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
			return fmt.Errorf("cterm: refusing to replace non-regular/symlink theme %q", path)
		}
	} else if !errors.Is(lerr, os.ErrNotExist) {
		return fmt.Errorf("cterm: theme path %q: %w", path, lerr)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("cterm: replace theme %q: %w", path, err)
	}
	return nil
}

// SaveThemeFile сохраняет тему в произвольный файл - экспорт темы
// (SPEC U2 п.5). Путь с "~" разворачивается в домашний каталог; каталог
// должен существовать (экспорт не создаёт деревьев молча).
func SaveThemeFile(path string, th vt.Theme) error {
	path = expandHome(strings.TrimSpace(path))
	if path == "" {
		return fmt.Errorf("%w: empty theme path", ErrBadConfig)
	}
	return writeThemeFile(path, th, "")
}

// LoadThemeFile читает тему из файла - импорт темы (SPEC U2 п.5).
func LoadThemeFile(path string) (vt.Theme, error) {
	path = expandHome(strings.TrimSpace(path))
	if path == "" {
		return vt.Theme{}, fmt.Errorf("%w: empty theme path", ErrBadConfig)
	}
	data, err := ReadRegularLimited(path, maxConfigReadBytes)
	if err != nil {
		return vt.Theme{}, fmt.Errorf("cterm: read theme %q: %w", path, err)
	}
	return vt.LoadTheme(data)
}

// EOF: "themes.go"
