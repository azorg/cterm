// File: "themes_test.go"

package cterm

import (
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// Test_ThemeSlots - редактор темы покрывает фон, текст, курсор,
// выделение и 16 цветов ANSI; значения читаются и пишутся.
func Test_ThemeSlots(t *testing.T) {
	slots := ThemeSlots()
	require.Equal(t, 20, len(slots), "4 цвета + 8 normal + 8 bright")

	th, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)
	for _, s := range slots {
		got := s.Get(&th)
		s.Set(&th, got)
		require.Equal(t, got, s.Get(&th),
			"поле %q не сохранило цвет", s.Key)
	}
	// Изменение доезжает до темы и пересобирает палитру.
	var bg ThemeSlot
	for _, s := range slots {
		if s.Key == "background" {
			bg = s
		}
	}
	bg.Set(&th, color.RGBA{R: 1, G: 2, B: 3, A: 0xff})
	require.NoError(t, th.Build())
	require.Equal(t, color.RGBA{R: 1, G: 2, B: 3, A: 0xff},
		th.BackgroundColor())
}

// Test_ParseColor - форматы цвета: #rgb, #rrggbb, #rrggbbaa; мусор
// отвергается (fail-closed).
func Test_ParseColor(t *testing.T) {
	c, err := ParseColor("#102030")
	require.NoError(t, err)
	require.Equal(t, color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}, c)

	c, err = ParseColor("102030")
	require.NoError(t, err)
	require.Equal(t, uint8(0x10), c.R)

	c, err = ParseColor("#abc")
	require.NoError(t, err)
	require.Equal(t, color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}, c)

	c, err = ParseColor("#11223344")
	require.NoError(t, err)
	require.Equal(t, uint8(0x11), c.R)
	require.Equal(t, uint8(0x44), c.A)

	for _, bad := range []string{"", "#12", "#12345", "#gggggg", "red"} {
		_, err := ParseColor(bad)
		require.ErrorIs(t, err, ErrBadColor, "значение %q", bad)
	}

	// Формат и разбор согласованы.
	require.Equal(t, "#102030", FormatColor(color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}))
	require.Equal(t, "#10203080",
		FormatColor(color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0x80}))
}

// Test_ResolveTheme_UserFileOverridesBuiltin - регресс бага 0137:
// пользовательский файл темы с именем ВСТРОЕННОЙ темы («dark») обязан
// использоваться при следующем старте, иначе «сохранил под именем
// встроенной — файл создан, но не применяется». Удаление файла
// возвращает встроенную тему.
func Test_ResolveTheme_UserFileOverridesBuiltin(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	builtin, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)
	want := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}

	th := builtin.Clone()
	th.Background = want
	path, err := SaveTheme("dark", th)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(dir, "cterm", "themes", "dark.yaml"), path)

	got, err := ResolveTheme(ThemeConfig{Name: "dark"})
	require.NoError(t, err)
	require.Equal(t, want, got.Background,
		"пользовательский файл важнее встроенной темы")

	// Явный файл (theme.file) по-прежнему главнее.
	got, err = ResolveTheme(ThemeConfig{File: path})
	require.NoError(t, err)
	require.Equal(t, want, got.Background)

	// Удалили файл - снова встроенная тема.
	require.NoError(t, os.Remove(path))
	got, err = ResolveTheme(ThemeConfig{Name: "dark"})
	require.NoError(t, err)
	require.Equal(t, builtin.Background, got.Background)
}

// Test_SaveTheme - тема сохраняется в каталог пользовательских тем,
// читается обратно (ResolveTheme) и не подменяет чужие файлы.
func Test_SaveTheme(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	th, ok := vt.BuiltinTheme("green-unix")
	require.True(t, ok)
	th.Background = color.RGBA{R: 1, G: 2, B: 3, A: 0xff}

	path, err := SaveTheme("my-theme", th)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(dir, "cterm", "themes", "my-theme.yaml"), path)
	fi, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), fi.Mode().Perm())

	got, err := ResolveTheme(ThemeConfig{Name: "my-theme"})
	require.NoError(t, err)
	require.Equal(t, "my-theme", got.Name)
	require.NotEqual(t, th.Description, got.Description,
		"описание встроенной темы не должно переезжать в пользовательскую")
	require.Equal(t, color.RGBA{R: 1, G: 2, B: 3, A: 0xff}, got.Background)

	// Некорректные имена и пустая тема отвергаются.
	for _, bad := range []string{"", "..", "a/b"} {
		_, err := SaveTheme(bad, th)
		require.ErrorIs(t, err, ErrBadConfig, "имя %q", bad)
	}
	broken := th.Clone()
	broken.Normal = nil
	_, err = SaveTheme("broken", broken)
	require.Error(t, err)
}

// Test_ThemeDir - каталог тем следует XDG (или ~/.config/cterm/themes).
func Test_ThemeDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	require.Equal(t, filepath.Join(dir, "cterm", "themes"), ThemeDir())
}

// Test_SaveThemeFile - экспорт темы в произвольный файл (SPEC U2 п.5):
// атомарная запись, права 0600, обратное чтение даёт ту же тему,
// существующий файл заменяется.
func Test_SaveThemeFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "my-theme.yaml")
	th, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)
	th.Normal[1] = color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}

	require.NoError(t, SaveThemeFile(path, th))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm(),
		"тема - часть конфигурации пользователя")

	back, err := LoadThemeFile(path)
	require.NoError(t, err)
	require.Equal(t, th.Normal[1], back.Normal[1])
	require.Equal(t, th.Background, back.Background)

	// Повторная запись заменяет файл (временных файлов не остаётся).
	th.Normal[2] = color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}
	require.NoError(t, SaveThemeFile(path, th))
	back, err = LoadThemeFile(path)
	require.NoError(t, err)
	require.Equal(t, th.Normal[2], back.Normal[2])
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Equal(t, 1, len(entries), "в каталоге только файл темы")

	// Ошибки: пустой путь, отсутствующий каталог, битый файл.
	require.ErrorIs(t, SaveThemeFile("", th), ErrBadConfig)
	require.Error(t, SaveThemeFile(filepath.Join(dir, "no", "t.yaml"), th),
		"несуществующий каталог - ошибка")

	bad := filepath.Join(dir, "bad.yaml")
	require.NoError(t, os.WriteFile(bad, []byte("not: [a: theme"), 0o600))
	_, err = LoadThemeFile(bad)
	require.Error(t, err)
	_, err = LoadThemeFile(filepath.Join(dir, "missing.yaml"))
	require.Error(t, err)
	_, err = LoadThemeFile("")
	require.ErrorIs(t, err, ErrBadConfig)
}

// Test_ThemeNames - список тем для выпадающего списка (SPEC U2 п.5):
// встроенные имена, без повторов, по алфавиту.
func Test_ThemeNames(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	names := ThemeNames()
	require.True(t, len(names) >= len(vt.BuiltinThemeNames()),
		"все встроенные темы в списке")
	for _, want := range []string{"dark", "light", "green-unix", "gost",
		"dracula", "gruvbox", "nord", "catppuccin", "tokyo-night",
		"one-dark", "one-half"} {
		require.Contains(t, names, want, "тема %q", want)
	}
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	require.Equal(t, sorted, names, "список по алфавиту")

	// Пользовательская тема из каталога попадает в список.
	dir := ThemeDir()
	require.NoError(t, os.MkdirAll(dir, 0o700))
	th, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)
	require.NoError(t, SaveThemeFile(filepath.Join(dir, "mytheme.yaml"), th))
	require.Contains(t, ThemeNames(), "mytheme")
}

// EOF: "themes_test.go"
