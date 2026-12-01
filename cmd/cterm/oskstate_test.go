// File: "oskstate_test.go"

//go:build gui

/*
Тесты файла состояния экранной клавиатуры (cmd/cterm/oskstate.go):
формат совместим со старым {"ru":...}, чтение обоих вариантов,
атомарная запись и мягкая деградация при битом файле.
*/
package main

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"github.com/azorg/cterm/pkg/fyneosk"
	"github.com/azorg/cterm/pkg/testify/require"
)

// oskTestDir изолирует XDG_STATE_HOME на время теста.
func oskTestDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	return dir
}

// Test_OSKState_RoundTrip - раскладка и свёрнутость переживают запись
// и чтение; файл лежит в <XDG_STATE_HOME>/cterm/osk.json.
func Test_OSKState_RoundTrip(t *testing.T) {
	dir := oskTestDir(t)
	p := fyneosk.New(fyneosk.Sink{})
	p.SetLanguage(fyneosk.Russian)
	p.SetCollapsed(true)
	p.SetCompact(true)

	saveOSKState(p, true)
	path := filepath.Join(dir, "cterm", "osk.json")
	_, err := os.Stat(path)
	require.NoError(t, err, "файл состояния записан")

	// Полное состояние (раскладка, свёрнутость, режим клавиатуры).
	p2 := fyneosk.New(fyneosk.Sink{})
	require.True(t, loadOSKState(p2), "состояние прочитано")
	require.Equal(t, fyneosk.Russian, p2.Language())
	require.True(t, p2.Collapsed())
	require.True(t, p2.Compact(), "режим клавиатуры восстановлен")

	// Старый формат {"ru":true,...} (до compact) тоже читается.
	require.NoError(t, os.WriteFile(path,
		[]byte(`{"ru":true,"collapsed":false}`), 0o600))
	p2b := fyneosk.New(fyneosk.Sink{})
	require.True(t, loadOSKState(p2b))
	require.Equal(t, fyneosk.Russian, p2b.Language())
	require.False(t, p2b.Collapsed())
	require.False(t, p2b.Compact(), "в старом файле режима нет - расширенная")

	// Новый формат {"language":"en"} читается и переключает раскладку.
	require.NoError(t, os.WriteFile(path,
		[]byte(`{"language":"en","collapsed":true}`), 0o600))
	p3 := fyneosk.New(fyneosk.Sink{})
	p3.SetLanguage(fyneosk.Russian)
	require.True(t, loadOSKState(p3))
	require.Equal(t, fyneosk.English, p3.Language())
	require.True(t, p3.Collapsed())
}

// Test_OSKState_BrokenFileIgnored - битый файл не мешает старту.
func Test_OSKState_BrokenFileIgnored(t *testing.T) {
	dir := oskTestDir(t)
	path := filepath.Join(dir, "cterm", "osk.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(`{not json`), 0o600))

	p := fyneosk.New(fyneosk.Sink{})
	require.False(t, loadOSKState(p), "битый файл не считается прочитанным")
	require.Equal(t, fyneosk.English, p.Language(), "битый файл - умолчания")
	require.False(t, p.Collapsed())
}

// Test_OSKState_NilPanel - nil-панель не паникует (окно без --osk):
// видимость сохраняется, панель не читается.
func Test_OSKState_NilPanel(t *testing.T) {
	oskTestDir(t)
	saveOSKState(nil, false)
	require.False(t, loadOSKState(nil))
}

// Test_OSKState_LocaleLanguage - при первом запуске раскладка берётся из
// локали: ru_* → ЙЦУКЕН, иначе английская (замечание на планшете
// 2026.11.21: на русской прошивке клавиатура открывалась английской).
func Test_OSKState_LocaleLanguage(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "ru_RU.UTF-8")
	require.Equal(t, fyneosk.Russian, oskLanguageFromLocale())
	t.Setenv("LANG", "en_US.UTF-8")
	require.Equal(t, fyneosk.English, oskLanguageFromLocale())
	t.Setenv("LANG", "")
	require.Equal(t, fyneosk.English, oskLanguageFromLocale())
}

// Test_OSKState_KeyScale - высота клавиш сохраняется в osk.json и
// восстанавливается (Приложение B OSK-SPEC, пункт 1).
func Test_OSKState_KeyScale(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)

	p := fyneosk.New(fyneosk.Sink{})
	p.Resize(fyne.NewSize(1200, 400))
	p.SetKeyScale(1.2)
	saveOSKState(p, true)

	p2 := fyneosk.New(fyneosk.Sink{})
	if !loadOSKState(p2) {
		t.Fatal("состояние не прочитано")
	}
	if got := fyneosk.KeyScale(); got < 1.19 || got > 1.21 {
		t.Fatalf("KeyScale после чтения = %v, ждали 1.2", got)
	}
	if got := p2.ScaleWidth(); got != 1200 {
		t.Fatalf("ScaleWidth после чтения = %v, ждали 1200", got)
	}
	p2.SetKeyScale(0)
}

// Test_OSKState_VisibleAndScaleSaved - регресс бага 0140: ВИДИМОСТЬ
// клавиатуры и её масштаб сохраняются ВСЕГДА (и без --osk), а панель может
// быть ещё не создана — тогда прежние настройки не теряются.
func Test_OSKState_VisibleAndScaleSaved(t *testing.T) {
	dir := oskTestDir(t)
	path := filepath.Join(dir, "cterm", "osk.json")

	// Панели нет (клавиатуру не открывали): видимость всё равно пишется.
	saveOSKState(nil, false)
	vis, ok := savedOSKVisible()
	require.True(t, ok, "видимость записана даже без панели")
	require.False(t, vis)

	// Появилась панель: масштаб клавиш и видимость.
	p := fyneosk.New(fyneosk.Sink{})
	p.SetKeyScale(0.72)
	saveOSKState(p, true)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), `"visible":true`)
	require.Contains(t, string(data), `"key-scale":0.72`)

	vis, ok = savedOSKVisible()
	require.True(t, ok)
	require.True(t, vis, "показанная клавиатура запомнена")

	// Настройки не потерялись, если панели нет, а видимость меняется.
	saveOSKState(nil, false)
	p2 := fyneosk.New(fyneosk.Sink{})
	require.True(t, loadOSKState(p2))
	require.Equal(t, float32(0.72), p2.State().KeyScale,
		"масштаб клавиш не потерян")
	vis, ok = savedOSKVisible()
	require.True(t, ok)
	require.False(t, vis)
}

// Test_WantOSKAtStart - баг 0140: --osk принудительно показывает, иначе
// восстанавливается сохранённая видимость; первый запуск в мобильном режиме
// показывает клавиатуру, на десктопе - нет.
func Test_WantOSKAtStart(t *testing.T) {
	require.True(t, wantOSKAtStart(true, false, false, true),
		"--osk принудительно показывает")
	require.True(t, wantOSKAtStart(true, false, false, false))
	require.True(t, wantOSKAtStart(false, false, true, true),
		"сохранённая видимость")
	require.False(t, wantOSKAtStart(false, false, false, true))
	require.True(t, wantOSKAtStart(false, true, false, false),
		"первый запуск в --mobile - клавиатура показана")
	require.False(t, wantOSKAtStart(false, false, false, false),
		"первый запуск на десктопе - скрыта")
}

// EOF: "oskstate_test.go"
