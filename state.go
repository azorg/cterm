// File: "state.go"

package cterm

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/azorg/cterm/pkg/fyneterm"

	"github.com/goccy/go-yaml"
)

// WindowState - состояние окна, сохраняемое между запусками (SPEC C8).
//
// Файл состояния отделён от конфигурации: cterm.yaml переносим между
// машинами, а размер окна и позиция привязаны к рабочему месту и
// мониторам.
type WindowState struct {
	// Width, Height - размер терминала в знаках.
	Width int `yaml:"width" json:"width"`

	// Height - число строк.
	Height int `yaml:"height" json:"height"`

	// PxW, PxH - фактический размер окна в пикселях (канва). Нужен, потому
	// что сетка знаков зависит от клавиатуры: состояние, записанное без
	// --osk, при следующем запуске С клавиатурой давало окно выше на её
	// высоту. Пиксели восстанавливают размер точно.
	PxW *int `yaml:"px-width,omitempty" json:"px-width,omitempty"`
	PxH *int `yaml:"px-height,omitempty" json:"px-height,omitempty"`

	// X, Y - позиция окна на рабочем столе (если известна).
	X int `yaml:"x,omitempty" json:"x,omitempty"`
	Y int `yaml:"y,omitempty" json:"y,omitempty"`

	// UIScale - масштаб интерфейса (SPEC W2c): сохраняется, чтобы
	// следующий запуск начался с него; nil - не задан (1.0).
	UIScale *float64 `yaml:"ui-scale,omitempty" json:"ui-scale,omitempty"`

	// UIScaleAuto - масштаб был подобран автоматически (U-57, мобильное
	// представление), а не выбран пользователем. nil - файл старой версии
	// (трактуем как «авто», чтобы первый запуск на планшете подобрал
	// масштаб под 80 колонок). false - пользователь менял масштаб сам, и
	// при следующем старте он ВОССТАНАВЛИВАЕТСЯ, а не пересчитывается
	// (баг 0143: масштаб не сохранялся на планшете).
	UIScaleAuto *bool `yaml:"ui-scale-auto,omitempty" json:"ui-scale-auto,omitempty"`

	// MobileOrientation - последняя ориентация мобильного представления
	// (SPEC-MOBILE M1.4): portrait|landscape. Пусто - не было.
	MobileOrientation string `yaml:"mobile-orientation,omitempty" json:"mobile-orientation,omitempty"`

	// Opacity - псевдопрозрачность фона, с которой окно закрыто
	// (SPEC W7). Хранится здесь, а не в cterm.yaml: прозрачность, как и
	// геометрия, привязана к рабочему месту.
	//
	// Указатель: nil - «неизвестно» (файл старой версии или прозрачность
	// не задавалась), значение 0 - полностью прозрачный фон (допустимое
	// значение шкалы 0..100%, баг 0027). Без указателя 0 нельзя было бы
	// отличить от «не задано».
	Opacity *float64 `yaml:"opacity,omitempty" json:"opacity,omitempty"`

	// FontSize - действующий размер шрифта в пунктах (SPEC I10): общий для
	// ВСЕХ вкладок и плиток, меняется Ctrl+plus/minus/0. Базовый размер -
	// font.size в cterm.yaml; сюда попадает последний выбранный клавишами
	// (приоритет: флаги --font-size/CTERM_FONT_SIZE > файл состояния >
	// cterm.yaml). Указатель: nil - «не задано» (файл старой версии или
	// размер не меняли), тогда действует font.size.
	FontSize *float64 `yaml:"font-size,omitempty" json:"font-size,omitempty"`

	// Help - сохранённая геометрия ОКНА ПОМОЩИ (SPEC U11): размер и позиция
	// запоминаются так же, как у главного окна и окна настроек.
	Help SettingsGeometry `yaml:"help,omitempty" json:"help,omitempty"`

	// Settings - сохранённая геометрия окна настроек (SPEC U2/C8): оно
	// тоже не должно каждый раз открываться в углу экрана.
	Settings SettingsGeometry `yaml:"settings,omitempty" json:"settings,omitempty"`

	// Layouts - любимая раскладка плиток для каждого числа (SPEC U4/L11,
	// doc/history/tiles-layouts/tiles.txt): ключ - число плиток, значение - имя варианта
	// ("2x1", "1|4", ...). Сохраняется независимо от того, включено ли
	// восстановление дерева раскладки.
	Layouts map[string]string `yaml:"layouts,omitempty" json:"layouts,omitempty"`

	// Layout - раскладка окон на момент закрытия (SPEC U4/L7/L9):
	// режим, пресет и дерево плиток. Пустая секция - файл старой
	// версии (вкладки).
	Layout LayoutState `yaml:"layout,omitempty" json:"layout,omitempty"`

	// FullScreen - окно было развёрнуто на весь экран.
	//
	// Размер и позиция в этом случае относятся к ОБЫЧНОМУ окну (до
	// разворота): иначе при следующем запуске восстанавливался бы размер
	// экрана, и выйти из полноэкранного режима было бы невозможно
	// (баг 0020).
	FullScreen bool `yaml:"fullscreen,omitempty" json:"fullscreen,omitempty"`

	// PositionKnown - позиция была получена от оконной системы.
	//
	// Fyne v2.8 не отдаёт позицию окна, поэтому её читает платформенный
	// слой (X11: _NET_FRAME_EXTENTS + геометрия окна, см.
	// pkg/fyneterm.WindowFramePosition). false - позиция неизвестна, и
	// сохранённая X/Y не применяется (SPEC C8).
	PositionKnown bool `yaml:"position-known,omitempty" json:"position-known,omitempty"`
}

// LayoutState - сохранённая раскладка (SPEC U4/L7).
//
// Tree - JSON дерева в формате fyneterm.Serialize:
// {"split":["H",0.5,a,b]} | {"pane":{"id":"pane-1","title":"..."}}.
// Содержимое терминалов и команды НЕ сохраняются (SPEC U4 §4.7):
// сеансы при восстановлении создаются заново.
type LayoutState struct {
	// Mode - tabs|tiles (пусто - tabs): режим, в котором пользователь
	// работал. Сохраняется и восстанавливается как состояние (SPEC
	// U4/L14), но СОСТАВ листов - нет: на старте одна сессия, поэтому
	// tiles применяется к одной плите (без автодобавления второй).
	Mode string `yaml:"mode,omitempty" json:"mode,omitempty"`
	// Preset - сетка плиток (1x1, 2x2, ...).
	Preset string `yaml:"preset,omitempty" json:"preset,omitempty"`
	// Tree - дерево плиток (JSON, см. fyneterm.Serialize).
	//
	// Приложением НЕ пишется и не читается (требование пользователя
	// 2026.11.20): сеансы/вкладки/плитки не восстанавливаются, окно
	// открывается с одной сессией. Поле оставлено для совместимости со
	// старыми файлами состояния (при чтении игнорируется).
	Tree string `yaml:"tree,omitempty" json:"tree,omitempty"`
}

// ErrBadState - файл состояния не читается.
var ErrBadState = errors.New("cterm: bad window state")

// maxStateFileSize - предел размера файла состояния (защита от OOM на
// подменённом файле устройства/огромном файле).
const maxStateFileSize = 1 << 20

// stateEUID подменяется в тестах для проверки root-ветки.
var stateEUID = os.Geteuid

// StatePath возвращает путь файла состояния окна:
// $CTERM_STATE, иначе $XDG_STATE_HOME/cterm/window.yaml,
// иначе ~/.local/state/cterm/window.yaml.
func StatePath() string {
	if p := os.Getenv("CTERM_STATE"); p != "" {
		return expandHome(p)
	}
	// Каталог зависит от платформы (SPEC X4): XDG_STATE_HOME или
	// ~/.local/state на Linux/BSD, %LOCALAPPDATA% на Windows,
	// Application Support на macOS.
	dir := stateDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "window.yaml")
}

// LoadState читает состояние окна. Отсутствие файла - не ошибка:
// возвращается пулевое состояние и found=false.
func LoadState(path string) (WindowState, bool, error) {
	if path == "" {
		return WindowState{}, false, nil
	}
	data, err := readStateRegular(path, maxStateFileSize)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return WindowState{}, false, nil
		}
		return WindowState{}, false, fmt.Errorf("%w: %v", ErrBadState, err)
	}
	var st WindowState
	if err := yaml.Unmarshal(data, &st); err != nil {
		return WindowState{}, false, fmt.Errorf("%w: %s: %v", ErrBadState, path, err)
	}
	if st.Width <= 0 || st.Height <= 0 {
		return WindowState{}, false, fmt.Errorf("%w: %s: bad size %dx%d",
			ErrBadState, path, st.Width, st.Height)
	}
	return st, true, nil
}

// SaveState записывает состояние окна АТОМАРНО (временный файл в том же
// каталоге + fsync + rename, права 0600).
//
// Оборванный запуск, переполненный диск или SIGKILL не должны оставлять
// полузаписанный window.yaml: иначе следующий старт прочитает битый файл
// и потеряет геометрию. Ссылка (symlink) разыменовывается - запись идёт
// в цель, ссылка остаётся ссылкой; специальные файлы (устройство, FIFO)
// отвергаются: rename заменил бы их обычным файлом.
//
// Ошибки записи не критичны для работы приложения: вызывающий обычно
// только сообщает о них в stderr.
func SaveState(path string, st WindowState) error {
	if path == "" {
		return fmt.Errorf("%w: empty state path", ErrBadState)
	}
	if st.Width <= 0 || st.Height <= 0 {
		return fmt.Errorf("%w: bad size %dx%d", ErrBadState, st.Width, st.Height)
	}
	target, err := resolveStateTarget(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("cterm: create state dir %q: %w", dir, err)
	}
	data, err := yaml.Marshal(st)
	if err != nil {
		return fmt.Errorf("cterm: marshal state: %w", err)
	}
	tmp, err := os.CreateTemp(dir, "window-*.yaml")
	if err != nil {
		return fmt.Errorf("cterm: write state: %w", err)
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
	// fsync: данные должны оказаться на диске ДО rename, иначе после
	// сброса питания по имени может обнаружиться пустой файл.
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		return fmt.Errorf("cterm: replace state %q: %w", target, err)
	}
	return nil
}

// resolveStateTarget возвращает путь, по которому можно безопасно делать
// атомарную замену: symlink разыменовывается, специальные файлы не
// принимаются (fail-closed).
func resolveStateTarget(path string) (string, error) {
	if err := checkStateParents(path); err != nil {
		return "", err
	}
	fi, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return path, nil
		}
		return "", fmt.Errorf("%w: %v", ErrBadState, err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if stateEUID() == 0 {
			return "", fmt.Errorf("%w: %q is a symlink under root",
				ErrBadState, path)
		}
		target, err := filepath.EvalSymlinks(path)
		if err != nil {
			return "", fmt.Errorf("%w: resolve symlink %q: %v",
				ErrBadState, path, err)
		}
		fi, err = os.Stat(target)
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrBadState, err)
		}
		if !fi.Mode().IsRegular() {
			return "", fmt.Errorf("%w: %q is not a regular file",
				ErrBadState, target)
		}
		return target, nil
	}
	if !fi.Mode().IsRegular() {
		return "", fmt.Errorf("%w: %q is not a regular file",
			ErrBadState, path)
	}
	return path, nil
}

// configSetsWindowSize проверяет, заданы ли размеры окна в файле
// конфигурации (ключи window.width/window.height присутствуют).
//
// Используется только для диагностики: файл состояния ВАЖНЕЕ
// конфигурации (SPEC C8), иначе `--mkconf` (пишет в конфигурацию все
// ключи с умолчаниями) навсегда отменял бы сохранённый размер окна.
func configSetsWindowSize(path string) (width, height bool) {
	if path == "" {
		return false, false
	}
	data, err := ReadRegularLimited(path, maxConfigReadBytes)
	if err != nil {
		return false, false
	}
	var probe struct {
		Window struct {
			Width  *int `yaml:"width"`
			Height *int `yaml:"height"`
		} `yaml:"window"`
	}
	if err := yaml.Unmarshal(data, &probe); err != nil {
		return false, false
	}
	return probe.Window.Width != nil, probe.Window.Height != nil
}

// WindowPosition возвращает позицию окна для восстановления и признак
// «позиция известна»: флаги (--position, -g ...+X+Y) важнее файла
// состояния (SPEC C8).
func (a *App) WindowPosition() ([2]int, bool) {
	if a == nil {
		return [2]int{}, false
	}
	if a.Position != nil {
		return *a.Position, true
	}
	if a.StateFound && a.WindowState.PositionKnown {
		return [2]int{a.WindowState.X, a.WindowState.Y}, true
	}
	return [2]int{}, false
}

// applyState дополняет конфигурацию сохранённым размером окна,
// прозрачностью и признаком полноэкранного режима.
//
// Приоритет (SPEC C8): флаги (-g/--position) > файл состояния >
// конфигурация > умолчания. Конфигурация даёт размер ПЕРВОГО запуска:
// после первого закрытия окна действует сохранённый размер. Иначе
// `--mkconf`, который пишет в cterm.yaml все ключи с умолчаниями,
// навсегда отменял бы файл состояния - размер окна не запоминался бы
// (баг 0017). Принудительно задать размер можно флагом -g.
//
// Возвращает true, если размер был взят из файла состояния.
func applyState(cfg *Config, st WindowState, found bool,
	setByFlags [6]bool) bool {
	if !found || cfg == nil {
		return false
	}
	// Что выключено в state.save-* - не читаем: иначе в файле осталось бы
	// старое значение, и «отключённое» сохранение продолжало бы работать.
	st = cfg.FilterState(st)
	used := false
	if !setByFlags[0] && st.Width > 0 {
		cfg.Window.Width = st.Width
		used = true
	}
	if !setByFlags[1] && st.Height > 0 {
		cfg.Window.Height = st.Height
		used = true
	}
	// setByFlags[2] - прозрачность, [3] - полноэкранный режим.
	if !setByFlags[2] {
		if v, ok := st.OpacityValue(); ok {
			cfg.Window.Opacity = v
			used = true
		}
	}
	if !setByFlags[3] {
		cfg.Window.FullScreen = st.FullScreen
	}
	// setByFlags[4] - размер шрифта (--font-size/CTERM_FONT_SIZE).
	if !setByFlags[4] {
		if v, ok := st.FontSizeValue(); ok {
			cfg.Font.Size = v
			used = true
		}
	}
	// setByFlags[5] - масштаб UI (--ui-scale/CTERM_UI_SCALE). Здесь
	// масштаб - МНОЖИТЕЛЬ: приоритет флаги > состояние > конфигурация.
	if !setByFlags[5] {
		if v, ok := st.UIScaleValue(); ok {
			cfg.UI.Scale = v
			used = true
		}
	}
	// Параметры раскладки (SPEC U4/L14): из состояния берутся РЕЖИМ
	// (tabs|tiles - «как пользователь работал») и ПРЕСЕТ (сетка).
	// Состав листов/сеансы НЕ восстанавливаются: старт с ОДНОЙ сессией.
	// Поэтому сохранённый режим плиток применяется к одной плите (без
	// автодобавления второй - иначе выход с двумя плитками давал две
	// панели, хотя две вкладки не восстанавливались).
	if st.Layout.Mode == LayoutTabs || st.Layout.Mode == LayoutTiles {
		cfg.Layout.Mode = st.Layout.Mode
	}
	if st.Layout.Preset != "" {
		if _, _, err := fyneterm.ParsePreset(st.Layout.Preset); err == nil {
			cfg.Layout.Preset = st.Layout.Preset
		}
	}
	return used
}

// SaveHelpGeometry АТОМАРНО записывает геометрию окна помощи в файл
// состояния, не дожидаясь закрытия главного окна (SPEC U11).
//
// Раньше геометрия копилась только в памяти и попадала в window.yaml при
// закрытии ГЛАВНОГО окна: если cterm завершался аварийно (или окно помощи
// закрывали, а приложение оставалось работать), размер/позиция окна помощи
// «терялись» (замечание пользователя 2026.11.20).
//
// Остальные поля состояния сохраняются: читаем текущий файл, меняем только
// Help и пишем атомарно (temp+fsync+rename, как SaveState). Если файла ещё
// нет (первый запуск), ничего не пишем - его создаст главное окно при
// закрытии (SaveState требует валидный размер окна).
func SaveHelpGeometry(path string, g SettingsGeometry, base WindowState) error {
	if path == "" {
		return nil
	}
	st, found, err := LoadState(path)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBadState, err)
	}
	if !found {
		// Файла ещё нет (первый запуск/после --reset): пишем состояние с
		// ТЕКУЩИМ (или стартовым) размером окна, чтобы не потерять
		// геометрию справки. При следующем нормальном закрытии главное
		// окно обновит поля своим состоянием.
		st = base
	}
	if st.Width <= 0 || st.Height <= 0 {
		// SaveState требует валидный размер: берём классический 80x25.
		st.Width, st.Height = 80, 25
	}
	st.Help = g
	return SaveState(path, st)
}

// SettingsGeometry - размер и позиция окна настроек.
//
// Размер - в единицах Fyne (логические пиксели), позиция - в пикселях
// экрана (как у главного окна). Позиция известна только в Linux/X11.
type SettingsGeometry struct {
	// Width, Height - размер окна настроек; 0 - не сохранён.
	Width  int `yaml:"width,omitempty" json:"width,omitempty"`
	Height int `yaml:"height,omitempty" json:"height,omitempty"`

	// X, Y - позиция окна настроек на экране.
	X int `yaml:"x,omitempty" json:"x,omitempty"`
	Y int `yaml:"y,omitempty" json:"y,omitempty"`

	// PositionKnown - позиция была получена от оконной системы.
	PositionKnown bool `yaml:"position-known,omitempty" json:"position-known,omitempty"`
}

// SizeKnown сообщает, что размер окна настроек сохранён.
func (g SettingsGeometry) SizeKnown() bool { return g.Width > 0 && g.Height > 0 }

// OpacityValue возвращает прозрачность из состояния и признак «задана».
//
// nil или значение вне 0..1 - «неизвестно» (файл старой версии): тогда
// применяется прозрачность по умолчанию.
func (s WindowState) OpacityValue() (float64, bool) {
	if s.Opacity == nil {
		return 0, false
	}
	v := *s.Opacity
	if v < 0 || v > 1 {
		return 0, false
	}
	return v, true
}

// FontSizeValue возвращает действующий размер шрифта из состояния и
// признак «задан»: nil или значение вне допустимых пределов - «не
// задано» (тогда применяется font.size из конфигурации).
func (s WindowState) FontSizeValue() (float64, bool) {
	if s.FontSize == nil {
		return 0, false
	}
	v := *s.FontSize
	if v < fyneterm.MinFontSize || v > fyneterm.MaxFontSize {
		return 0, false
	}
	return v, true
}

// UIScaleValue возвращает масштаб интерфейса из состояния и признак
// «задан» (SPEC W2c); пределы 0.1..10, иначе значение недействительно.
func (s WindowState) UIScaleValue() (float64, bool) {
	if s.UIScale == nil {
		return 0, false
	}
	v := *s.UIScale
	if v < fyneterm.MinUIScale || v > fyneterm.MaxUIScale {
		return 0, false
	}
	return v, true
}

// UIScaleAutoValue сообщает, подобран ли масштаб автоматически.
// Второй результат - значение известно (файл старой версии его не имеет).
func (s WindowState) UIScaleAutoValue() (bool, bool) {
	if s.UIScaleAuto == nil {
		return false, false
	}
	return *s.UIScaleAuto, true
}

// SetUIScaleAuto записывает признак «масштаб подобран автоматически».
func (s *WindowState) SetUIScaleAuto(auto bool) { s.UIScaleAuto = &auto }

// SetUIScale записывает масштаб интерфейса в состояние.
func (s *WindowState) SetUIScale(v float64) { s.UIScale = &v }

// SetFontSize записывает действующий размер шрифта в состояние.
func (s *WindowState) SetFontSize(v float64) { s.FontSize = &v }

// FloatPtr возвращает указатель на float64: для полей-указателей
// состояния (Opacity) в тестах и приложении.
func FloatPtr(v float64) *float64 { return &v }

// SetOpacity записывает прозрачность в состояние (0 - допустимое
// значение: полностью прозрачный фон).
func (s *WindowState) SetOpacity(v float64) { s.Opacity = &v }

// FilterState обнуляет в состоянии то, что запрещено сохранять
// настройками state.save-* (SPEC C8).
//
// Одна и та же функция применяется при чтении и при записи состояния:
// выключенный признак не восстанавливается и не записывается.
func (c *Config) FilterState(st WindowState) WindowState {
	if c == nil {
		return st
	}
	if !c.State.SaveSizeEnabled() {
		st.Width, st.Height = 0, 0
	}
	if !c.State.SavePositionEnabled() {
		st.X, st.Y, st.PositionKnown = 0, 0, false
	}
	if !c.State.SaveOpacityEnabled() {
		st.Opacity = nil
	}
	st.Settings = c.FilterSettingsGeometry(st.Settings)
	st.Help = c.FilterSettingsGeometry(st.Help)
	if !c.State.SaveFullScreenEnabled() {
		st.FullScreen = false
	}
	if !c.State.SaveFontSizeEnabled() {
		st.FontSize = nil
	}
	return st
}

// StateForSave готовит состояние к записи: признаки, выключенные в
// state.save-*, берутся из ПРЕДЫДУЩЕГО состояния (SPEC C8).
//
// Именно «не обновлять», а не «записать ноль»: иначе файл стал бы
// невалидным (размер 0x0) или потерял бы ранее сохранённую позицию при
// выключенном сохранении позиции.
func (c *Config) StateForSave(prev, cur WindowState) WindowState {
	out := cur
	if c == nil {
		return out
	}
	if !c.State.SaveSizeEnabled() {
		out.Width, out.Height = prev.Width, prev.Height
	}
	if !c.State.SavePositionEnabled() {
		out.X, out.Y = prev.X, prev.Y
		out.PositionKnown = prev.PositionKnown
	}
	if !c.State.SaveOpacityEnabled() {
		out.Opacity = prev.Opacity
	}
	out.Settings = c.StateForSaveSettings(prev.Settings, cur.Settings)
	out.Help = c.StateForSaveSettings(prev.Help, cur.Help)
	if !c.State.SaveFullScreenEnabled() {
		out.FullScreen = prev.FullScreen
	}
	if !c.State.SaveFontSizeEnabled() {
		out.FontSize = prev.FontSize
	}
	return out
}

// FilterSettingsGeometry обнуляет то, что запрещено сохранять
// (state.save-size/save-position), для окна настроек.
func (c *Config) FilterSettingsGeometry(g SettingsGeometry) SettingsGeometry {
	if c == nil {
		return g
	}
	if !c.State.SaveSizeEnabled() {
		g.Width, g.Height = 0, 0
	}
	if !c.State.SavePositionEnabled() {
		g.X, g.Y, g.PositionKnown = 0, 0, false
	}
	return g
}

// StateForSaveSettings - то же, что StateForSave, для окна настроек:
// выключенный признак не обновляется (остаётся прежним).
func (c *Config) StateForSaveSettings(prev, cur SettingsGeometry) SettingsGeometry {
	if c == nil {
		return cur
	}
	if !c.State.SaveSizeEnabled() {
		cur.Width, cur.Height = prev.Width, prev.Height
	}
	if !c.State.SavePositionEnabled() {
		cur.X, cur.Y = prev.X, prev.Y
		cur.PositionKnown = prev.PositionKnown
	}
	return cur
}

// ResetState сбрасывает файл состояния окна (SPEC U2: кнопка «сбросить
// состояние» в окне настроек).
//
// Удаляется только файл состояния: конфигурация и темы не трогаются.
// Отсутствие файла - не ошибка (сбрасывать нечего).
func ResetState(path string) error {
	if path == "" {
		return fmt.Errorf("%w: empty state path", ErrBadState)
	}
	if err := checkStateParents(path); err != nil {
		return err
	}
	if fi, lerr := os.Lstat(path); lerr == nil &&
		fi.Mode()&os.ModeSymlink != 0 && stateEUID() == 0 {
		return fmt.Errorf("%w: refusing to remove symlink under root: %q",
			ErrBadState, path)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cterm: reset state %q: %w", path, err)
	}
	return nil
}

// legacyOpacity читает ключ window.opacity из файла конфигурации.
//
// Ключ УСТАРЕЛ (прозрачность живёт в файле состояния, SPEC W7), но
// читается, чтобы настройка из старых конфигураций не пропадала.
func legacyOpacity(path string) (float64, bool) {
	if path == "" {
		return 0, false
	}
	data, err := ReadRegularLimited(path, maxConfigReadBytes)
	if err != nil {
		return 0, false
	}
	var probe struct {
		Window struct {
			Opacity *float64 `yaml:"opacity"`
		} `yaml:"window"`
	}
	if err := yaml.Unmarshal(data, &probe); err != nil {
		return 0, false
	}
	if probe.Window.Opacity == nil {
		return 0, false
	}
	if v := *probe.Window.Opacity; v > 0 && v <= 1 {
		return v, true
	}
	return 0, false
}

// EOF: "state.go"

// checkStateParents отклоняет симлинки в родительских каталогах пути
// состояния при запуске с правами root. Путь разбирается без
// лексического сворачивания ".." (аудит AUD-2-09).
func checkStateParents(path string) error {
	if err := checkParentsNoSymlink(path, stateEUID()); err != nil {
		return fmt.Errorf("%w: %v", ErrBadState, err)
	}
	return nil
}

// readStateRegular читает файл состояния через один дескриптор:
// O_NOFOLLOW|O_NONBLOCK, проверка обычного файла и предела размера,
// io.LimitReader (аудит AUD-2-10/-12/-30).
func readStateRegular(path string, maxBytes int64) ([]byte, error) {
	if err := checkStateParents(path); err != nil {
		return nil, err
	}
	target := path
	fi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		if stateEUID() == 0 {
			return nil, fmt.Errorf("%q is a symlink under root", path)
		}
		target, err = filepath.EvalSymlinks(path)
		if err != nil {
			return nil, err
		}
	}
	f, err := openReadNoFollow(target)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("%q is not a regular file", path)
	}
	if st.Size() > maxBytes {
		return nil, fmt.Errorf("%s too large", path)
	}
	data, rerr := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if rerr != nil {
		return nil, rerr
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%s too large", path)
	}
	return data, nil
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
