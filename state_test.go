// File: "state_test.go"

//go:build gui || !gui

package cterm

import (
	"flag"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/azorg/cterm/pkg/genconf"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_State_RoundTrip проверяет запись и чтение файла состояния (SPEC C8).
func Test_State_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "window.yaml")

	st := WindowState{Width: 120, Height: 40}
	require.NoError(t, SaveState(path, st))

	got, found, err := LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, 120, got.Width)
	require.Equal(t, 40, got.Height)

	// Права файла - только владельцу.
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

// Test_State_Missing проверяет, что отсутствие файла - не ошибка.
func Test_State_Missing(t *testing.T) {
	st, found, err := LoadState(filepath.Join(t.TempDir(), "none.yaml"))
	require.NoError(t, err)
	require.False(t, found)
	require.Equal(t, 0, st.Width)

	// Пустой путь - тоже не ошибка (домашний каталог недоступен).
	_, found, err = LoadState("")
	require.NoError(t, err)
	require.False(t, found)
}

// Test_State_Broken проверяет, что битый файл даёт ErrBadState.
func Test_State_Broken(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	require.NoError(t, os.WriteFile(path, []byte("width: [::: "), 0o600))
	_, _, err := LoadState(path)
	require.ErrorIs(t, err, ErrBadState)

	// Отрицательный размер - тоже ошибка.
	path2 := filepath.Join(dir, "neg.yaml")
	require.NoError(t, os.WriteFile(path2, []byte("width: -5\nheight: 10\n"), 0o600))
	_, _, err = LoadState(path2)
	require.ErrorIs(t, err, ErrBadState)
}

// Test_State_SaveBad проверяет отказ на некорректном размере.
func Test_State_SaveBad(t *testing.T) {
	require.ErrorIs(t, SaveState(filepath.Join(t.TempDir(), "x.yaml"),
		WindowState{Width: 0, Height: 5}), ErrBadState)
}

// Test_State_Path проверяет выбор пути файла состояния.
func Test_State_Path(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("CTERM_STATE", "")
	require.Equal(t, filepath.Join(dir, "cterm", "window.yaml"), StatePath())

	custom := filepath.Join(dir, "my-state.yaml")
	t.Setenv("CTERM_STATE", custom)
	require.Equal(t, custom, StatePath())
}

// Test_Config_SetsWindowSize проверяет определение «размер задан явно».
func Test_Config_SetsWindowSize(t *testing.T) {
	dir := t.TempDir()

	full := filepath.Join(dir, "full.yaml")
	require.NoError(t, os.WriteFile(full,
		[]byte("window:\n  width: 120\n  height: 40\n"), 0o600))
	w, h := configSetsWindowSize(full)
	require.True(t, w)
	require.True(t, h)

	partial := filepath.Join(dir, "partial.yaml")
	require.NoError(t, os.WriteFile(partial,
		[]byte("window:\n  width: 120\n"), 0o600))
	w, h = configSetsWindowSize(partial)
	require.True(t, w)
	require.False(t, h)

	empty := filepath.Join(dir, "empty.yaml")
	require.NoError(t, os.WriteFile(empty, []byte("font:\n  size: 14\n"), 0o600))
	w, h = configSetsWindowSize(empty)
	require.False(t, w)
	require.False(t, h)

	w, h = configSetsWindowSize("")
	require.False(t, w)
	require.False(t, h)
}

// Test_Setup_StatePrecedence проверяет приоритет: флаги > состояние >
// конфигурация > умолчания (SPEC C8).
func Test_Setup_StatePrecedence(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "window.yaml")
	t.Setenv("CTERM_STATE", statePath)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "cfg"))
	t.Setenv("CTERM_CONFIG", "")

	require.NoError(t, SaveState(statePath, WindowState{Width: 70, Height: 20}))

	// 1. Файла конфигурации нет, флагов нет -> размер из состояния.
	app, err := Setup(nil)
	require.NoError(t, err)
	if app.Config.Window.Width != 70 || app.Config.Window.Height != 20 {
		t.Fatalf("из состояния ожидался 70x20, получено %dx%d (path=%q, warnings=%v)",
			app.Config.Window.Width, app.Config.Window.Height, app.StatePath, app.Warnings)
	}

	// 2. Флаг перекрывает состояние.
	app, err = Setup([]string{"-g", "90x25"})
	require.NoError(t, err)
	require.Equal(t, 90, app.Config.Window.Width)
	require.Equal(t, 25, app.Config.Window.Height)

	// 3. Регресс бага 0017: размер из конфигурации состояние НЕ
	// перекрывает - иначе `--mkconf` (пишет все ключи с умолчаниями)
	// навсегда отменял бы сохранённый размер и окно не запоминалось бы.
	cfgPath := filepath.Join(dir, "cterm.yaml")
	require.NoError(t, os.WriteFile(cfgPath,
		[]byte("window:\n  width: 55\n  height: 15\n"), 0o600))
	app, err = Setup([]string{"-c", cfgPath})
	require.NoError(t, err)
	require.Equal(t, 70, app.Config.Window.Width,
		"состояние важнее конфигурации: окно должно запоминать размер")
	require.Equal(t, 20, app.Config.Window.Height)

	// 4. Флаг -g по-прежнему важнее состояния (и конфигурации).
	app, err = Setup([]string{"-c", cfgPath, "-g", "100x30"})
	require.NoError(t, err)
	require.Equal(t, 100, app.Config.Window.Width)
	require.Equal(t, 30, app.Config.Window.Height)
}

// Test_Setup_BrokenState проверяет, что битый файл состояния не мешает
// запуску (SPEC C8): предупреждение + умолчания.
func Test_Setup_BrokenState(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "window.yaml")
	t.Setenv("CTERM_STATE", statePath)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "cfg"))
	t.Setenv("CTERM_CONFIG", "")
	require.NoError(t, os.WriteFile(statePath, []byte("width: [oops"), 0o600))

	app, err := Setup(nil)
	require.NoError(t, err)
	def := DefaultConfig()
	require.Equal(t, def.Window.Width, app.Config.Window.Width)
	require.True(t, len(app.Warnings) > 0, "должно быть предупреждение")
}

// Test_App_WindowPosition - регресс бага 0017: позиция окна
// восстанавливается из файла состояния, а флаги (--position,
// -g ...+X+Y) её перекрывают (SPEC C8).
func Test_App_WindowPosition(t *testing.T) {
	// Ни флагов, ни состояния - позиции нет.
	var empty App
	_, ok := empty.WindowPosition()
	require.False(t, ok)

	// Состояние без позиции - тоже нет.
	st := App{StateFound: true, WindowState: WindowState{Width: 80, Height: 25}}
	_, ok = st.WindowPosition()
	require.False(t, ok)

	// Позиция из файла состояния.
	st.WindowState.X, st.WindowState.Y = 500, 300
	st.WindowState.PositionKnown = true
	pos, ok := st.WindowPosition()
	require.True(t, ok)
	require.Equal(t, [2]int{500, 300}, pos)

	// Флаг важнее состояния.
	flagPos := [2]int{100, 150}
	st.Position = &flagPos
	pos, ok = st.WindowPosition()
	require.True(t, ok)
	require.Equal(t, [2]int{100, 150}, pos,
		"позиция из командной строки важнее файла состояния")

	// Позиция (0,0) из состояния - валидна, а не «не задана».
	origin := App{StateFound: true}
	origin.WindowState.PositionKnown = true
	pos, ok = origin.WindowPosition()
	require.True(t, ok)
	require.Equal(t, [2]int{0, 0}, pos)
}

// Test_State_PositionRoundTrip проверяет, что позиция окна переживает
// запись и чтение файла состояния.
func Test_State_PositionRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.yaml")
	want := WindowState{Width: 120, Height: 40, X: 640, Y: 480,
		PositionKnown: true}
	require.NoError(t, SaveState(path, want))
	got, found, err := LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, want, got)
}

// Test_Flags_WindowPosition проверяет разбор позиции из --position и
// -g КОЛxСТРОК+X+Y.
func Test_Flags_WindowPosition(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		want  *[2]int
		fails bool
	}{
		{name: "none", args: nil},
		{name: "position", args: []string{"--position", "100,150"},
			want: &[2]int{100, 150}},
		{name: "position-spaces", args: []string{"--position", " 7 , 9 "},
			want: &[2]int{7, 9}},
		{name: "geometry-pos", args: []string{"-g", "80x24+300+200"},
			want: &[2]int{300, 200}},
		{name: "geometry-size-only", args: []string{"-g", "80x24"}},
		{name: "geometry-negative", args: []string{"-g", "80x24-10-20"},
			want: &[2]int{-10, -20}},
		{name: "position-bad", args: []string{"--position", "100"},
			fails: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs := flag.NewFlagSet(ProgName, flag.ContinueOnError)
			fs.SetOutput(io.Discard)
			var fl Flags
			fl.Init(fs)
			require.NoError(t, fs.Parse(splitDashes(c.args)))
			fl.markSet(fs)
			got, err := fl.WindowPosition()
			if c.fails {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			if c.want == nil {
				require.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			require.Equal(t, *c.want, *got)
		})
	}
}

// Test_State_SaveAtomic - регресс: файл состояния пишется атомарно
// (temp+fsync+rename), права 0600, временных файлов не остаётся.
func Test_State_SaveAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "window.yaml")

	// Первая запись создаёт файл.
	require.NoError(t, SaveState(path, WindowState{Width: 80, Height: 25}))
	fi, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), fi.Mode().Perm(),
		"файл состояния должен быть 0600")

	// Вторая запись полностью заменяет содержимое (никаких хвостов
	// старого файла - иначе получился бы битый YAML).
	half := 0.5
	require.NoError(t, SaveState(path, WindowState{Width: 120, Height: 40,
		X: 10, Y: 20, PositionKnown: true, Opacity: &half, FullScreen: true}))
	got, found, err := LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, WindowState{Width: 120, Height: 40, X: 10, Y: 20,
		PositionKnown: true, Opacity: &half, FullScreen: true}, got)

	// Временных файлов рядом не осталось.
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, e := range entries {
		require.Equal(t, "window.yaml", e.Name(),
			"временный файл не должен оставаться: %s", e.Name())
	}
}

// Test_State_SaveThroughSymlink - запись идёт в цель ссылки, ссылка не
// подменяется обычным файлом (иначе пользователь потерял бы свою схему
// раскладки файлов состояния).
func Test_State_SaveThroughSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.yaml")
	link := filepath.Join(dir, "window.yaml")
	require.NoError(t, os.WriteFile(target,
		[]byte("width: 80\nheight: 25\n"), 0o600))
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	require.NoError(t, SaveState(link, WindowState{Width: 100, Height: 30}))
	fi, err := os.Lstat(link)
	require.NoError(t, err)
	require.True(t, fi.Mode()&os.ModeSymlink != 0,
		"ссылка должна остаться ссылкой")
	got, found, err := LoadState(target)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, 100, got.Width)
}

// Test_State_OpacityAndFullScreen - прозрачность и признак полного экрана
// сохраняются в файле состояния, а геометрия в полноэкранном режиме -
// от ОБЫЧНОГО окна (иначе из полного экрана не выйти, баг 0020).
func Test_State_OpacityAndFullScreen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.yaml")
	require.NoError(t, SaveState(path, WindowState{Width: 90, Height: 28,
		X: 300, Y: 200, PositionKnown: true, Opacity: FloatPtr(0.85), FullScreen: true}))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), "fullscreen: true")
	require.Contains(t, string(data), "opacity: 0.85")

	got, found, err := LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	require.True(t, got.FullScreen)
	v, ok := got.OpacityValue()
	require.True(t, ok)
	require.Equal(t, 0.85, v)
	require.Equal(t, 90, got.Width)
}

// Test_State_DefaultsOmitNewFields - в файле состояния не появляются
// лишние ключи: обычное окно без прозрачности даёт только width/height.
func Test_State_DefaultsOmitNewFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.yaml")
	require.NoError(t, SaveState(path, WindowState{Width: 80, Height: 25}))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NotContains(t, string(data), "fullscreen")
	require.NotContains(t, string(data), "opacity")
	require.NotContains(t, string(data), "position-known")
}

// Test_Setup_OpacityFromState - регресс SPEC W7: прозрачность живёт в
// файле состояния (не в cterm.yaml) и читается оттуда; флаг
// --opacity важнее состояния; старый ключ window.opacity в конфигурации
// остаётся запасным источником.
func Test_Setup_OpacityFromState(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "window.yaml")
	t.Setenv("CTERM_STATE", statePath)
	cfgDir := filepath.Join(dir, "cfg")
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	t.Setenv("CTERM_CONFIG", "")
	t.Setenv("CTERM_OPACITY", "")
	require.NoError(t, os.MkdirAll(cfgDir, 0o700))

	// 1. Состояние: прозрачность 0.5 -> действует.
	require.NoError(t, SaveState(statePath, WindowState{Width: 80,
		Height: 25, Opacity: FloatPtr(0.5)}))
	app, err := Setup(nil)
	require.NoError(t, err)
	require.Equal(t, 0.5, app.Config.Window.Opacity,
		"прозрачность должна браться из файла состояния")

	// 2. Флаг важнее состояния.
	app, err = Setup([]string{"--opacity", "0.7"})
	require.NoError(t, err)
	require.Equal(t, 0.7, app.Config.Window.Opacity)

	// 3. Старый ключ window.opacity в конфигурации - только если в
	// состоянии прозрачности нет.
	require.NoError(t, SaveState(statePath, WindowState{Width: 80, Height: 25}))
	cfgPath := filepath.Join(cfgDir, "cterm", "cterm.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(cfgPath), 0o700))
	require.NoError(t, os.WriteFile(cfgPath,
		[]byte("window:\n  opacity: 0.3\n"), 0o600))
	app, err = Setup(nil)
	require.NoError(t, err)
	require.Equal(t, 0.3, app.Config.Window.Opacity,
		"устаревший ключ из старой конфигурации не должен теряться")
}

// Test_Setup_FullScreenFromState - регресс бага 0020: признак полного
// экрана сохраняется в файле состояния и восстанавливается; флаг -F
// важнее.
func Test_Setup_FullScreenFromState(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "window.yaml")
	t.Setenv("CTERM_STATE", statePath)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "cfg"))
	t.Setenv("CTERM_CONFIG", "")

	require.NoError(t, SaveState(statePath, WindowState{Width: 90,
		Height: 28, FullScreen: true}))
	app, err := Setup(nil)
	require.NoError(t, err)
	require.True(t, app.Config.Window.FullScreen,
		"полноэкранный режим должен восстанавливаться из состояния")
	require.Equal(t, 90, app.Config.Window.Width)
	require.Equal(t, 28, app.Config.Window.Height,
		"размер должен остаться от ОБЫЧНОГО окна")
}

// Test_Config_OpacityNotPersisted - регресс SPEC W7: прозрачность не
// хранится в cterm.yaml (она в файле состояния), поэтому в шаблоне
// конфигурации ключа window.opacity быть не должно.
func Test_Config_OpacityNotPersisted(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Window.Opacity = 0.5
	path := filepath.Join(t.TempDir(), "cterm.yaml")
	require.NoError(t, emitConfig(genconf.FormatYAML, path, cfg))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	out := string(data)
	require.NotContains(t, out, "\n  opacity:",
		"window.opacity не должен писаться в cterm.yaml")
	require.Contains(t, out, "opacity-up:",
		"привязки прозрачности в конфигурации остаются")
}

// Test_Config_FilterState - регресс: state.save-* управляет тем, что
// читается и пишется в файл состояния (SPEC C8/U2).
func Test_Config_FilterState(t *testing.T) {
	cfg := DefaultConfig()
	st := WindowState{Width: 90, Height: 28, X: 10, Y: 20,
		PositionKnown: true, Opacity: FloatPtr(0.5), FullScreen: true}
	require.Equal(t, st, cfg.FilterState(st), "по умолчанию сохраняется всё")

	off := false
	cfg.State.SaveSize = &off
	got := cfg.FilterState(st)
	require.Equal(t, 0, got.Width)
	require.Equal(t, 0, got.Height)
	require.Equal(t, st.X, got.X, "позиция по-прежнему сохраняется")

	cfg.State.SavePosition = &off
	got = cfg.FilterState(st)
	require.False(t, got.PositionKnown)
	require.Equal(t, st.Opacity, got.Opacity)

	cfg.State.SaveOpacity = &off
	got = cfg.FilterState(st)
	require.Nil(t, got.Opacity, "прозрачность не сохраняется - «неизвестно»")
	require.True(t, got.FullScreen)

	cfg.State.SaveFullScreen = &off
	require.False(t, cfg.FilterState(st).FullScreen)
}

// Test_Setup_StateSaveDisabled - выключенный state.save-size/opacity
// означает, что сохранённые значения НЕ применяются при старте.
func Test_Setup_StateSaveDisabled(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "window.yaml")
	t.Setenv("CTERM_STATE", statePath)
	cfgDir := filepath.Join(dir, "cfg")
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	t.Setenv("CTERM_CONFIG", "")
	require.NoError(t, os.MkdirAll(cfgDir, 0o700))

	require.NoError(t, SaveState(statePath, WindowState{Width: 120,
		Height: 40, Opacity: FloatPtr(0.5)}))
	cfgPath := filepath.Join(cfgDir, "cterm", "cterm.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(cfgPath), 0o700))
	require.NoError(t, os.WriteFile(cfgPath, []byte(
		"window:\n  width: 80\n  height: 25\n"+
			"state:\n  save-size: false\n  save-opacity: false\n"), 0o600))

	app, err := Setup(nil)
	require.NoError(t, err)
	require.Equal(t, 80, app.Config.Window.Width,
		"размер не восстанавливается: state.save-size=false")
	require.Equal(t, 25, app.Config.Window.Height)
	require.Equal(t, float64(1), app.Config.Window.Opacity,
		"прозрачность не восстанавливается: state.save-opacity=false")
}

// Test_ResetState - сброс файла состояния: файл удаляется, повторный
// сброс не считается ошибкой (SPEC U2).
func Test_ResetState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.yaml")
	require.NoError(t, SaveState(path, WindowState{Width: 80, Height: 25}))
	require.NoError(t, ResetState(path))
	_, err := os.Stat(path)
	require.True(t, os.IsNotExist(err))
	require.NoError(t, ResetState(path), "повторный сброс - не ошибка")
	require.Error(t, ResetState(""))
}

// Test_Config_StateDefaults - умолчания state.save-*: сохранять всё
// (nil-указатели трактуются как «да»).
func Test_Config_StateDefaults(t *testing.T) {
	cfg := DefaultConfig()
	require.True(t, cfg.State.SaveSizeEnabled())
	require.True(t, cfg.State.SavePositionEnabled())
	require.True(t, cfg.State.SaveOpacityEnabled())
	require.True(t, cfg.State.SaveFullScreenEnabled())

	var empty StateConfig
	require.True(t, empty.SaveSizeEnabled(), "nil - умолчание «сохранять»")
	require.True(t, empty.SavePositionEnabled())
	require.True(t, empty.SaveOpacityEnabled())
	require.True(t, empty.SaveFullScreenEnabled())
	require.False(t, Enabled(&[]bool{false}[0]))
}

// Test_Config_StateForSave - выключенный признак не обновляется при
// записи: в файл уходят прежние значения, а не нули (SPEC C8/U2).
func Test_Config_StateForSave(t *testing.T) {
	prev := WindowState{Width: 90, Height: 28, X: 10, Y: 20,
		PositionKnown: true, Opacity: FloatPtr(0.6), FullScreen: false}
	cur := WindowState{Width: 120, Height: 40, X: 50, Y: 60,
		PositionKnown: true, Opacity: FloatPtr(0.9), FullScreen: true}

	cfg := DefaultConfig()
	require.Equal(t, cur, cfg.StateForSave(prev, cur),
		"по умолчанию всё обновляется")

	off := false
	cfg.State.SaveSize = &off
	cfg.State.SaveOpacity = &off
	got := cfg.StateForSave(prev, cur)
	require.Equal(t, prev.Width, got.Width, "размер не обновляется")
	require.Equal(t, prev.Height, got.Height)
	require.Equal(t, cur.X, got.X, "позиция обновляется")
	require.Equal(t, prev.Opacity, got.Opacity,
		"прозрачность не обновляется")
	require.True(t, got.FullScreen, "полный экран обновляется")
}

// Test_State_SettingsGeometry - геометрия окна настроек сохраняется и
// читается вместе с состоянием главного окна (SPEC U2/C8).
func Test_State_SettingsGeometry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.yaml")
	st := WindowState{Width: 80, Height: 25,
		Settings: SettingsGeometry{Width: 900, Height: 640,
			X: 40, Y: 30, PositionKnown: true}}
	require.NoError(t, SaveState(path, st))

	got, found, err := LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, st.Settings, got.Settings)
	require.True(t, got.Settings.SizeKnown())

	// Выключенные state.save-* не применяются и не обновляются.
	off := false
	cfg := DefaultConfig()
	cfg.State.SaveSize = &off
	f := cfg.FilterState(st).Settings
	require.Equal(t, 0, f.Width, "размер окна настроек не сохраняется")
	require.Equal(t, 0, f.Height)
	require.True(t, f.PositionKnown, "позиция по-прежнему сохраняется")
	cfg.State.SaveSize = nil
	cfg.State.SavePosition = &off
	filtered := cfg.FilterState(st).Settings
	require.Equal(t, 900, filtered.Width)
	require.False(t, filtered.PositionKnown,
		"позиция окна настроек не сохраняется")

	// При записи выключенное берётся из прежнего состояния, включённое -
	// из текущего (SPEC C8).
	prev := SettingsGeometry{Width: 800, Height: 600,
		X: 1, Y: 2, PositionKnown: true}
	cur := SettingsGeometry{Width: 900, Height: 640,
		X: 30, Y: 40, PositionKnown: true}
	saved := cfg.StateForSaveSettings(prev, cur)
	require.Equal(t, 900, saved.Width, "размер сохраняется")
	require.Equal(t, 640, saved.Height)
	require.Equal(t, 1, saved.X, "позиция не обновляется (save-position off)")
	require.Equal(t, 2, saved.Y)
}

// Test_State_FontSize - действующий размер шрифта (SPEC I10) - общее
// состояние всех вкладок/плиток: пишется в window.yaml, читается с
// приоритетом флаг --font-size > файл состояния > cterm.yaml; выключенный
// state.save-font-size не применяется и не пишется.
func Test_State_FontSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "window.yaml")
	st := WindowState{Width: 80, Height: 25}
	st.SetFontSize(19.5)
	require.NoError(t, SaveState(path, st))
	got, found, err := LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	v, ok := got.FontSizeValue()
	require.True(t, ok)
	require.Equal(t, 19.5, v)

	// Мусор в файле игнорируется (действует font.size конфигурации).
	got.SetFontSize(1000)
	if v, ok := got.FontSizeValue(); ok {
		t.Fatalf("значение вне пределов не должно читаться: %v", v)
	}

	// Приоритет: флаги > состояние > конфигурация.
	cfg := DefaultConfig()
	cfg.Font.Size = 12
	applyState(&cfg, got, true, [6]bool{})
	require.Equal(t, 12.0, cfg.Font.Size,
		"мусор в состоянии не применяется - остаётся font.size")
	got.SetFontSize(19.5)
	cfg = DefaultConfig()
	cfg.Font.Size = 12
	require.True(t, applyState(&cfg, got, true, [6]bool{}))
	require.Equal(t, 19.5, cfg.Font.Size, "размер из состояния")
	cfg = DefaultConfig()
	cfg.Font.Size = 12
	applyState(&cfg, got, true, [6]bool{false, false, false, false, true})
	require.Equal(t, 12.0, cfg.Font.Size, "флаг --font-size важнее состояния")

	// state.save-font-size=false: не применяется и не пишется.
	cfg = DefaultConfig()
	cfg.State.SaveFontSize = boolPtr(false)
	filtered := cfg.FilterState(got)
	if v, ok := filtered.FontSizeValue(); ok {
		t.Fatalf("save-font-size=false: размер не должен применяться: %v", v)
	}
	// При записи выключенный признак «не обновляется»: остаётся то, что
	// было в предыдущем состоянии (как у размера/позиции окна).
	prev := WindowState{Width: 80, Height: 25}
	saved := cfg.StateForSave(prev, got)
	if v, ok := saved.FontSizeValue(); ok {
		t.Fatalf("save-font-size=false: размер не должен писаться: %v", v)
	}
	prev.SetFontSize(16)
	saved = cfg.StateForSave(prev, got)
	if v, ok := saved.FontSizeValue(); !ok || v != 16 {
		t.Fatalf("save-font-size=false: должен остаться прежний: %v %v", v, ok)
	}
}

// Test_SaveHelpGeometry_Atomic - регресс 2026.11.20: геометрия окна помощи
// сохраняется в файл состояния СРАЗУ при его закрытии, атомарно, не дожидаясь
// закрытия главного окна. Остальные поля состояния не теряются.
func Test_SaveHelpGeometry_Atomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "window.yaml")
	require.NoError(t, SaveState(path, WindowState{Width: 100, Height: 30,
		FullScreen: true}))

	g := SettingsGeometry{Width: 700, Height: 500, X: 20, Y: 30,
		PositionKnown: true}
	require.NoError(t, SaveHelpGeometry(path, g, WindowState{Width: 80,
		Height: 25}))

	got, found, err := LoadState(path)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, g, got.Help, "геометрия окна помощи записана")
	require.Equal(t, 100, got.Width, "остальные поля сохранены")
	require.Equal(t, 30, got.Height)
	require.True(t, got.FullScreen)

	// Нет файла (первый запуск): геометрия НЕ теряется - создаём
	// состояние с базовым размером окна (баг 2026.11.20: после --reset
	// размер окна справки «почему-то не сохранялся»).
	empty := filepath.Join(dir, "none.yaml")
	base := WindowState{Width: 80, Height: 25}
	require.NoError(t, SaveHelpGeometry(empty, g, base))
	got2, found2, err := LoadState(empty)
	require.NoError(t, err)
	require.True(t, found2)
	require.Equal(t, g, got2.Help, "геометрия сохранена при первом запуске")
	require.Equal(t, 80, got2.Width)

	// Путь не задан - тихо ничего не делаем.
	require.NoError(t, SaveHelpGeometry("", g, base))
}

// Test_State_UIScale - масштаб UI в файле состояния (SPEC W2c): запись,
// чтение с проверкой пределов и приоритет флагов над состоянием.
func Test_State_UIScale(t *testing.T) {
	closeTo := func(want, got float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Fatalf("получено %v, ожидалось %v", got, want)
		}
	}
	var st WindowState
	_, ok := st.UIScaleValue()
	require.False(t, ok, "не задан - нет значения")

	st.SetUIScale(2.5)
	v, ok := st.UIScaleValue()
	require.True(t, ok)
	closeTo(2.5, v)

	// Вне пределов 0.1..10 значение недействительно (fail-closed).
	st.SetUIScale(50)
	_, ok = st.UIScaleValue()
	require.False(t, ok)
	st.SetUIScale(0)
	_, ok = st.UIScaleValue()
	require.False(t, ok)

	// Состояние подхватывается, если масштаб не задан флагом; флаг важнее.
	cfg := DefaultConfig()
	st.SetUIScale(1.5)
	require.True(t, applyState(&cfg, st, true, [6]bool{}))
	closeTo(1.5, cfg.UI.Scale)

	cfg = DefaultConfig()
	applyState(&cfg, st, true, [6]bool{false, false, false, false, false, true})
	closeTo(1, cfg.UI.Scale)
}

// EOF: "state_test.go"
