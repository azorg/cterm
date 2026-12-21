// File: "widget_test.go"

package fyneterm

import (
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/azorg/cterm/pkg/testify/require"
	"github.com/azorg/cterm/pkg/vt"
)

// recSession - сеанс для тестов: запоминает записанный ввод.
type recSession struct {
	*PipeSession
	mu   sync.Mutex
	writ []byte
}

// Write записывает ввод и запоминает его.
func (r *recSession) Write(p []byte) (int, error) {
	r.mu.Lock()
	r.writ = append(r.writ, p...)
	r.mu.Unlock()
	return len(p), nil
}

// reset очищает накопленный ввод (тесты проверяют события по частям).
func (r *recSession) reset() {
	r.mu.Lock()
	r.writ = nil
	r.mu.Unlock()
}

// Written возвращает накопленный ввод.
func (r *recSession) Written() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]byte(nil), r.writ...)
}

// newTestTerminal создаёт виджет с сеансом-заглушкой для тестов.
func newTestTerminal(t *testing.T, cols, rows int, cfg Config) (*Terminal, *recSession) {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(cols, rows)
	require.NoError(t, err)

	sess := &recSession{PipeSession: NewPipeSession(cols, rows)}
	cfg.Terminal = term
	cfg.Session = sess
	cfg.Scrollback = 1000

	w, err := NewTerminal(cfg)
	require.NoError(t, err)
	// Тесты рисуют кадр явно (drawFrame): отложенная перерисовка из
	// горутины вывода гонялась бы с ними (см. noScheduledRefresh).
	w.noScheduledRefresh = true
	// Подгоняем размер виджета под сетку, чтобы не менять cols/rows.
	w.Resize(fyne.NewSize(float32(cols)*float32(w.cellW), float32(rows)*float32(w.cellH)))
	return w, sess
}

// Test_Config_Defaults проверяет значения по умолчанию.
func Test_Config_Defaults(t *testing.T) {
	cfg := DefaultConfig()
	require.Equal(t, 10000, cfg.Scrollback)
	require.Equal(t, 14.0, cfg.Font.Size)
	require.Equal(t, float64(1), cfg.Opacity)
	require.True(t, cfg.CopyOnSelect)
	require.Equal(t, "classic", cfg.Theme.Name)

	// normalize заполняет пустые поля.
	var empty Config
	empty.normalize()
	require.Equal(t, 14.0, empty.Font.Size)
	require.Equal(t, float64(1), empty.Font.Zoom)
	require.Equal(t, float64(1), empty.Opacity)
	require.Equal(t, float64(0.0), empty.WallpaperDarken)
	require.True(t, empty.Theme.Name != "")
}

// Test_Config_Validate проверяет обязательные поля.
func Test_Config_Validate(t *testing.T) {
	_, err := NewTerminal(Config{})
	require.ErrorIs(t, err, ErrNoTerminal)
}

// Test_Terminal_Create проверяет создание виджета и размеры сетки.
func Test_Terminal_Create(t *testing.T) {
	w, _ := newTestTerminal(t, 40, 12, DefaultConfig())

	cols, rows := w.GridSize()
	require.Equal(t, 40, cols)
	require.Equal(t, 12, rows)

	cw, ch := w.CellSize()
	require.True(t, cw > 0)
	require.True(t, ch > 0)
	require.True(t, w.MinSize().Width > 0)
	require.True(t, w.Terminal() != nil)
	require.True(t, w.Session() != nil)
}

// Test_Terminal_FeedAndSelect проверяет вывод и выделение всего текста.
func Test_Terminal_FeedAndSelect(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
	sess.Feed([]byte("one\r\ntwo\r\nthree"))
	waitOutput(t, w, "three")

	w.SelectAll()
	text := w.SelectionText()
	require.Contains(t, text, "one")
	require.Contains(t, text, "two")
	require.Contains(t, text, "three")

	w.ClearSelection()
	require.Equal(t, "", w.SelectionText())
}

// Test_Terminal_Scroll проверяет прокрутку истории.
func Test_Terminal_Scroll(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	// Строки РАЗНЫЕ, и ждём последнюю: с одинаковыми «line» waitOutput
	// возвращался после первой, и пока разбирался остаток вывода, тест
	// успевал снять ScrollbackLen - клампинг и проверка видели разные
	// значения (флейк CI, баг 0010).
	for i := 0; i < 50; i++ {
		sess.Feed([]byte("line-" + itoa(i) + "\r\n"))
	}
	waitOutput(t, w, "line-49")

	require.Equal(t, 0, w.ScrollOffset())
	require.True(t, w.Terminal().ScrollbackLen() > 0)

	w.ScrollBy(10)
	require.Equal(t, 10, w.ScrollOffset())

	w.ScrollBy(-100)
	require.Equal(t, 0, w.ScrollOffset(), "ниже «живого» экрана не уходим")

	w.ScrollBy(1000)
	require.Equal(t, w.Terminal().ScrollbackLen(), w.ScrollOffset(),
		"выше начала истории не уходим")
}

// Test_Terminal_Paste проверяет вставку с bracketed paste.
func Test_Terminal_Paste(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())

	// Программа не включала режим 2004: вставка «как есть».
	require.True(t, w.pasteText("hello"))
	require.Equal(t, "hello", string(sess.Written()))

	// Вставка из CLIPBOARD (через Fyne) также работает.
	setClipboard("from-clipboard")
	require.True(t, w.Paste())
	require.Contains(t, string(sess.Written()), "from-clipboard")
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()

	// Включаем bracketed paste последовательностью самой программы.
	sess.Feed([]byte("\x1b[?2004h"))
	waitModes(t, w, func(m vt.Modes) bool { return m.BracketedPaste })

	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	require.True(t, w.pasteText("vim"))
	require.Equal(t, "\x1b[200~vim\x1b[201~", string(sess.Written()))

	// Настройка «Совместимость»: bracketed paste можно выключить - тогда
	// текст уходит как есть, даже если программа просила обёртку.
	w.SetBracketedPaste(false)
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	require.True(t, w.pasteText("vim"))
	require.Equal(t, "vim", string(sess.Written()))

	// Обратно включили - обёртка снова есть.
	w.SetBracketedPaste(true)
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	require.True(t, w.pasteText("vim"))
	require.Equal(t, "\x1b[200~vim\x1b[201~", string(sess.Written()))
}

// Test_Terminal_AltBackspace - Meta-Backspace уходит как ESC 0x7f
// (backward-kill-word в readline), в т.ч. когда Fyne присылает его
// через TypedShortcut, а не TypedKey.
func Test_Terminal_AltBackspace(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
	w.TypedShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyBackspace,
		Modifier: fyne.KeyModifierAlt,
	})
	require.Equal(t, "\x1b\x7f", string(sess.Written()))
}

// Test_Terminal_AltArrowsPassThrough - регресс решения 16.19: привязка
// фокуса переехала на Super+стрелки, а Alt+стрелки (pi, vim, readline)
// должны уходить программе мета-последовательностями, а не поглощаться.
func Test_Terminal_AltArrowsPassThrough(t *testing.T) {
	reg := NewRegistry()
	called := 0
	reg.Add(&Action{
		ID: "layout-focus-left", Label: "Focus Pane Left",
		Category: CategoryLayout, Bindings: mustBind(t, "Super+Left"),
		Handler: func() { called++ },
	})
	w, sess := newTestTerminal(t, 40, 6, Config{Actions: reg})

	// Super+Left - локальное действие, в программу не уходит.
	w.TypedShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyLeft,
		Modifier: fyne.KeyModifierSuper,
	})
	require.Equal(t, 1, called)
	require.Equal(t, 0, len(sess.Written()))

	// Alt+стрелки - программа получает CSI-последовательности.
	w.TypedShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyLeft,
		Modifier: fyne.KeyModifierAlt,
	})
	require.Equal(t, "\x1b[1;3D", string(sess.Written()))

	sess.reset()
	w.TypedShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyUp,
		Modifier: fyne.KeyModifierAlt,
	})
	require.Equal(t, "\x1b[1;3A", string(sess.Written()))
	require.Equal(t, 1, called, "Alt+Up не должен вызывать действие")
}

// Test_Terminal_Keys проверяет передачу клавиш в программу.
func Test_Terminal_Keys(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())

	w.TypedRune('a')
	require.Equal(t, "a", string(sess.Written()))

	// Ctrl+C без выделения должен уходить программе как 0x03
	// (Fyne присылает такие сочетания через TypedShortcut).
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	w.TypedShortcut(&desktop.CustomShortcut{
		KeyName:  fyne.KeyName("c"),
		Modifier: fyne.KeyModifierControl,
	})
	require.Equal(t, "\x03", string(sess.Written()))

	// Ctrl+Shift+C при пустом выделении тоже уходит программе (0x03),
	// а при непустом - копирует (см. Test_Terminal_Copy).

	// Служебные клавиши кодируются как обычно.
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	w.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	require.Equal(t, "\x1b[A", string(sess.Written()))
}

// Test_Terminal_SpaceOnce - регресс бага 0231: нажатие пробела в
// glfw-драйвере Fyne доставляется ДВУМЯ вызовами - нажатие клавиши
// (TypedKey с fyne.KeySpace) и печатный символ (TypedRune ' ' из
// char-колбэка). Программа должна получить ровно ОДИН пробел: раньше
// KeySpace кодировался в plainKeys и пробел уходил дважды
// (`cd ¦ x` -> `cd ¦¦ x`, e2e-замер: 20 20).
//
// С Ctrl/Alt char-событие НЕ приходит (plain=false), поэтому там
// байты даёт путь модифицированных клавиш: Ctrl+Space = NUL 0x00
// (readline: set-mark), Alt+Space = ESC " " (Meta-Space, баг 0227).
func Test_Terminal_SpaceOnce(t *testing.T) {
	// Порядок и состав событий - как у драйвера: KeyDown/TypedKey, затем
	// TypedRune.
	press := func(w *Terminal, mod fyne.KeyModifier, shift bool) {
		w.TypedKey(&fyne.KeyEvent{Name: fyne.KeySpace})
		w.TypedRune(' ')
		_ = mod
		_ = shift
	}

	t.Run("пробел", func(t *testing.T) {
		w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
		press(w, 0, false)
		require.Equal(t, " ", string(sess.Written()))
	})

	t.Run("два пробела подряд", func(t *testing.T) {
		w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
		press(w, 0, false)
		press(w, 0, false)
		require.Equal(t, "  ", string(sess.Written()))
	})

	t.Run("пробел между буквами", func(t *testing.T) {
		w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
		w.TypedRune('c')
		w.TypedRune('d')
		press(w, 0, false)
		w.TypedRune('x')
		require.Equal(t, "cd x", string(sess.Written()))
	})

	t.Run("Shift+пробел", func(t *testing.T) {
		w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
		w.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
		press(w, fyne.KeyModifierShift, true)
		w.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
		require.Equal(t, " ", string(sess.Written()))
	})

	t.Run("Ctrl+Space = NUL", func(t *testing.T) {
		w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
		w.KeyDown(&fyne.KeyEvent{Name: desktop.KeyControlLeft})
		// Драйвер отдаёт Ctrl+Space сочетанием, char-события нет.
		w.TypedShortcut(&desktop.CustomShortcut{
			KeyName:  fyne.KeySpace,
			Modifier: fyne.KeyModifierControl,
		})
		w.KeyUp(&fyne.KeyEvent{Name: desktop.KeyControlLeft})
		require.Equal(t, "\x00", string(sess.Written()))
	})

	t.Run("Alt+Space = ESC \" \"", func(t *testing.T) {
		w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
		w.KeyDown(&fyne.KeyEvent{Name: desktop.KeyAltLeft})
		w.TypedShortcut(&desktop.CustomShortcut{
			KeyName:  fyne.KeySpace,
			Modifier: fyne.KeyModifierAlt,
		})
		w.KeyUp(&fyne.KeyEvent{Name: desktop.KeyAltLeft})
		require.Equal(t, "\x1b ", string(sess.Written()))
	})

	t.Run("SendKey (экранная клавиатура)", func(t *testing.T) {
		// Sink клавиатуры отдаёт НАЗВАННУЮ клавишу через SendKey: путь
		// общий с EncodeKey, одиночный пробел обязан остаться.
		w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
		require.True(t, w.SendKey(fyne.KeySpace, Modifiers{}))
		require.Equal(t, " ", string(sess.Written()))
	})
}

// Test_Terminal_CtrlCAlwaysInterrupts - регресс бага 0172: Ctrl+C должен
// уходить программе как 0x03 ДАЖЕ при активном выделении. Раньше
// Fyne ShortcutCopy при любом выделении копировал и не отправлял SIGINT;
// на планшете оставшееся от касания выделение не давало остановить
// `find /`. Копирование - Ctrl+Shift+C / меню.
func Test_Terminal_CtrlCAlwaysInterrupts(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
	sess.Feed([]byte("find output\r\n"))
	waitOutput(t, w, "find output")

	// Без выделения - 0x03 (как и раньше).
	w.ClearSelection()
	sess.reset()
	w.TypedShortcut(&fyne.ShortcutCopy{})
	require.Equal(t, "\x03", string(sess.Written()),
		"Ctrl+C без выделения - SIGINT")

	// С активным выделением - тоже SIGINT, а не копирование втихую.
	w.SelectAll()
	require.NotEqual(t, "", w.SelectionText())
	sess.reset()
	w.TypedShortcut(&fyne.ShortcutCopy{})
	require.Equal(t, "\x03", string(sess.Written()),
		"Ctrl+C при выделении обязан остановить программу")

	// Ctrl+Shift+C по-прежнему копирует и в программу ничего не пишет.
	sess.reset()
	w.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyName("C"),
		Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift})
	require.Equal(t, "", string(sess.Written()),
		"Ctrl+Shift+C не уходит программе")
}

// Test_Terminal_CtrlCExplicitCopy - если пользователь ЯВНО привязал
// действие copy к Ctrl+C, оно имеет приоритет: копирует и не шлёт 0x03.
func Test_Terminal_CtrlCExplicitCopy(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
	w.actions = defaultRegistry(w)
	if a := w.actions.Get(ActionCopy); a != nil {
		a.Bindings = []Binding{{Key: fyne.KeyName("C"),
			Mods: Modifiers{Ctrl: true}}}
	}
	sess.Feed([]byte("copy me\r\n"))
	waitOutput(t, w, "copy me")
	w.SelectAll()
	sess.reset()
	w.TypedShortcut(&fyne.ShortcutCopy{})
	require.Equal(t, "", string(sess.Written()),
		"явная привязка copy к Ctrl+C: в программу не пишем")
}

// Test_Terminal_Copy проверяет копирование в CLIPBOARD через Fyne.
func Test_Terminal_Copy(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
	sess.Feed([]byte("copy me"))
	waitOutput(t, w, "copy me")

	w.SelectAll()
	require.True(t, w.CopySelection())
	require.Contains(t, getClipboard(), "copy me")
}

// Test_Terminal_SetTheme проверяет смену темы.
func Test_Terminal_SetTheme(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	th, ok := vt.BuiltinTheme("green-unix")
	require.True(t, ok)
	w.SetTheme(th)
	require.Equal(t, "green-unix", w.Config().Theme.Name)
}

// Test_Terminal_KeepsEngineTheme - регресс бага 0009: виджет с нулевой
// Config.Theme перетирал тему движка темой по умолчанию, поэтому в cterm
// любая выбранная тема выглядела как "dark". Теперь нулевое поле означает
// «тема движка».
func Test_Terminal_KeepsEngineTheme(t *testing.T) {
	light, ok := vt.BuiltinTheme("light")
	require.True(t, ok)

	// Движок уже с темой, конфигурация виджета тему не задаёт.
	engine, err := vt.New(20, 5)
	require.NoError(t, err)
	engine.SetTheme(light)

	cfg := DefaultConfig()
	cfg.Theme = vt.Theme{}
	cfg.Terminal = engine

	app := test.NewApp()
	t.Cleanup(app.Quit)

	w, err := NewTerminal(cfg)
	require.NoError(t, err)
	require.Equal(t, "light", w.Config().Theme.Name,
		"виджет не должен затирать тему движка")
	require.Equal(t, "light", engine.Theme().Name)
	// Отрисовка берёт цвета из Config.Theme - проверяем сам цвет фона.
	require.Equal(t, light.Background, w.Config().Theme.Background)
}

// Test_Terminal_SetOpacity проверяет ограничение прозрачности.
func Test_Terminal_SetOpacity(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	w.SetOpacity(0.5)
	require.Equal(t, 0.5, w.Config().Opacity)
	require.Equal(t, 0.5, w.Opacity())
	w.SetOpacity(5)
	require.Equal(t, 1.0, w.Config().Opacity, "больше 1 зажимается")
	w.SetOpacity(-1)
	require.Equal(t, 0.0, w.Config().Opacity, "меньше 0 зажимается в 0")
	// 0 - допустимое значение (полностью прозрачный фон), а не «не задано».
	w.SetOpacity(0)
	require.Equal(t, 0.0, w.Opacity())
	require.True(t, w.Config().OpacitySet)
}

// Test_Image_ScaleCover проверяет масштабирование подложки.
func Test_Image_ScaleCover(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 10, 10))
	dst := scaleCover(src, 40, 20)
	require.Equal(t, 40, dst.Bounds().Dx())
	require.Equal(t, 20, dst.Bounds().Dy())
}

// Test_Image_BoxBlur проверяет размытие (цвета усредняются).
func Test_Image_BoxBlur(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 5; x++ {
			c := color.RGBA{R: 255, A: 255}
			if x >= 2 {
				c = color.RGBA{B: 255, A: 255}
			}
			src.Set(x, y, c)
		}
	}
	got := boxBlur(src, 2)
	// На границе красно-синего должна появиться промежуточная компонента.
	mid := got.RGBAAt(2, 2)
	require.True(t, mid.R > 0 && mid.B > 0, "размытие должно смешать цвета")
}

// Test_Wallpaper_ParseXWD проверяет разбор формата xwd.
func Test_Wallpaper_ParseXWD(t *testing.T) {
	const (
		w        = 2
		h        = 2
		headerSz = 100
	)
	data := make([]byte, headerSz+w*h*4)
	put := func(i int, v uint32) { binary.BigEndian.PutUint32(data[i*4:], v) }
	put(0, headerSz) // header_size
	put(2, 2)        // pixmap_format (ZPixmap)
	put(3, 24)       // depth
	put(4, w)        // width
	put(5, h)        // height
	put(7, 0)        // byte_order: LSBFirst
	put(11, 32)      // bits_per_pixel
	put(12, w*4)     // bytes_per_line
	put(19, 0)       // ncolors
	// Пиксели: BGRX, красный в (0,0), зелёный в (1,0).
	data[headerSz+0], data[headerSz+1], data[headerSz+2] = 0, 0, 255
	data[headerSz+4], data[headerSz+5], data[headerSz+6] = 0, 255, 0

	img, err := parseXWD(data)
	require.NoError(t, err)
	require.Equal(t, w, img.Bounds().Dx())
	c := img.At(0, 0).(color.RGBA)
	require.Equal(t, uint8(255), c.R)
	c = img.At(1, 0).(color.RGBA)
	require.Equal(t, uint8(255), c.G)
}

// Test_Wallpaper_ParseXWDBad проверяет отказ на битом xwd.
func Test_Wallpaper_ParseXWDBad(t *testing.T) {
	_, err := parseXWD([]byte("short"))
	require.ErrorIs(t, err, ErrUnsupportedPlatform)

	data := make([]byte, 100)
	binary.BigEndian.PutUint32(data[0:], 100)
	binary.BigEndian.PutUint32(data[16:], 0) // width = 0
	_, err = parseXWD(data)
	require.ErrorIs(t, err, ErrUnsupportedPlatform)
}

// Test_LoadWallpaper проверяет загрузку подложки из PNG.
func Test_LoadWallpaper(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "wall.png")
	f, err := os.Create(path)
	require.NoError(t, err)
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	img.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	require.NoError(t, png.Encode(f, img))
	require.NoError(t, f.Close())

	got, err := LoadWallpaper(path)
	require.NoError(t, err)
	require.Equal(t, 4, got.Bounds().Dx())

	_, err = LoadWallpaper(filepath.Join(dir, "absent.png"))
	require.Error(t, err)
}

// wallState возвращает кэши подложки (для тестов).
func wallState(t *Terminal) (win, desk *image.RGBA, known bool) {
	t.wallMu.Lock()
	defer t.wallMu.Unlock()
	return t.wallWin, t.wallDesk, t.rectKnown
}

// Test_Terminal_Wallpaper проверяет установку и снятие подложки.
func Test_Terminal_Wallpaper(t *testing.T) {
	cfg := DefaultConfig()
	// При opacity 1.0 подложка не рисуется вообще (баг 0026): тест про
	// подготовку фона в кадре, поэтому фон полупрозрачный.
	cfg.Opacity = 0.5
	w, _ := newTestTerminal(t, 20, 5, cfg)
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	w.SetWallpaper(img, 0)
	require.True(t, w.hasWallpaper())
	// Подложка готовится в кадре (размер растра зависит от масштаба).
	w.drawFrame(40, 20)
	win, _, _ := wallState(w)
	require.NotNil(t, win)
	require.Equal(t, 40, win.Bounds().Dx())
	require.Equal(t, 20, win.Bounds().Dy())
	w.SetWallpaper(nil, 0)
	require.False(t, w.hasWallpaper())
	win, desk, _ := wallState(w)
	require.Nil(t, win)
	require.Nil(t, desk)
}

// quadImage - картинка 200x200 из четырёх цветных квадрантов: левый
// верхний - красный, правый верхний - зелёный, левый нижний - синий,
// правый нижний - белый.
func quadImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	red := color.RGBA{R: 255, A: 255}
	green := color.RGBA{G: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			c := red
			switch {
			case x >= 100 && y < 100:
				c = green
			case x < 100 && y >= 100:
				c = blue
			case x >= 100 && y >= 100:
				c = white
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// Test_Wallpaper_CropWindow проверяет перевод окна в координаты фона.
func Test_Wallpaper_CropWindow(t *testing.T) {
	screen := image.Rect(0, 0, 200, 200)
	// Окно в правом нижнем квадранте: вырезается его часть.
	require.Equal(t, image.Rect(150, 150, 190, 170),
		cropWindow(screen, image.Rect(150, 150, 190, 170)))
	// Экран со смещением начала координат (второй монитор).
	shifted := image.Rect(1920, 0, 3840, 1080)
	got := cropWindow(shifted, image.Rect(2020, 100, 2100, 140))
	require.Equal(t, image.Rect(100, 100, 180, 140), got,
		"координаты окна должны переводиться в координаты фона")
	// Окно, вылезающее за экран: вырезка обрезается по границам фона.
	got = cropWindow(screen, image.Rect(180, 190, 260, 230))
	require.Equal(t, image.Rect(180, 190, 200, 200), got)
	// Окно целиком вне экрана - вырезать нечего.
	require.True(t, cropWindow(screen, image.Rect(300, 300, 340, 320)).Empty())
}

// markImage - картинка 400x400 из четырёх квадрантов 200x200 (те же
// цвета, что у quadImage, но крупнее): при раскладке «заполнить экран»
// 200x200 каждый квадрант занимает 100x100.
func markImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 400, 400))
	colors := [4]color.RGBA{
		{R: 255, A: 255},                 // левый верхний - красный
		{G: 255, A: 255},                 // правый верхний - зелёный
		{B: 255, A: 255},                 // левый нижний - синий
		{R: 255, G: 255, B: 255, A: 255}, // правый нижний - белый
	}
	for y := 0; y < 400; y++ {
		for x := 0; x < 400; x++ {
			i := 0
			if x >= 200 {
				i++
			}
			if y >= 200 {
				i += 2
			}
			img.SetRGBA(x, y, colors[i])
		}
	}
	return img
}

// Test_DesktopImage_Styles проверяет раскладку обоев по стилям рабочего
// стола: подложка должна совпадать с тем, как фон рисует окружение.
func Test_DesktopImage_Styles(t *testing.T) {
	src := markImage() // 400x400
	screen := image.Rect(0, 0, 200, 200)
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	red := color.RGBA{R: 255, A: 255}

	// Zoomed: заполнить экран - картинка уменьшается вдвое, значит
	// правый нижний квадрант занимает (100,100)-(199,199).
	got := desktopImage(src, screen, DesktopZoomed)
	require.Equal(t, 200, got.Bounds().Dx())
	require.Equal(t, white, got.RGBAAt(150, 150))
	require.Equal(t, red, got.RGBAAt(10, 10))

	// Stretched: 400x400 в 200x200 - тот же результат по цветам.
	got = desktopImage(src, screen, DesktopStretched)
	require.Equal(t, white, got.RGBAAt(150, 150))

	// Scaled: вдвое меньший экран 400x200 - картинка вписывается
	// (200x200) и центрируется, поля остаются прозрачными.
	wide := image.Rect(0, 0, 400, 200)
	got = desktopImage(src, wide, DesktopScaled)
	require.Equal(t, uint8(0), got.RGBAAt(10, 100).A, "поле должно быть прозрачным")
	require.Equal(t, red, got.RGBAAt(150, 50))

	// Centered: картинка больше экрана - виден её центр (у 400x400 это
	// стык квадрантов), без масштабирования.
	got = desktopImage(src, screen, DesktopCentered)
	require.Equal(t, white, got.RGBAAt(150, 150))

	// Tiled: маленькая картинка повторяется.
	tile := image.NewRGBA(image.Rect(0, 0, 4, 4))
	tile.SetRGBA(0, 0, white)
	got = desktopImage(tile, screen, DesktopTiled)
	require.Equal(t, white, got.RGBAAt(0, 0))
	require.Equal(t, white, got.RGBAAt(8, 8), "мозаика повторяется")
}

// Test_Terminal_WallpaperAlignedToWindow - регресс бага 0015: в окне
// была видна УМЕНЬШЕННАЯ КОПИЯ всего wallpaper, а не та часть фона
// рабочего стола, которая скрыта под окном. Теперь обои раскладываются
// по экрану, и окно показывает свой участок 1:1.
func Test_Terminal_WallpaperAlignedToWindow(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Wallpaper = markImage() // 400x400
	cfg.WallpaperMode = WallpaperDesktop
	cfg.WallpaperStyle = DesktopZoomed
	cfg.Opacity = 1
	cfg.WallpaperDarken = 0
	// Экран 200x200, окно стоит в правом нижнем квадранте.
	screen := image.Rect(0, 0, 200, 200)
	cfg.WindowRect = func() (image.Rectangle, image.Rectangle, error) {
		return screen, image.Rect(100, 100, 140, 120), nil
	}
	w, _ := newTestTerminal(t, 20, 5, cfg)
	require.True(t, w.needsWindowRect())

	got := drawBackdropForTest(t, w, 40, 20)
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	// Старое поведение (масштабирование всего фона в окно) дало бы в
	// левом верхнем углу красный квадрант - проверяем именно белый.
	require.Equal(t, white, got.RGBAAt(5, 5),
		"видна часть фона под окном, а не весь wallpaper в окне")
	require.Equal(t, white, got.RGBAAt(39, 19))

	// Окно переместили в левый верхний квадрант - подложка сдвинулась,
	// а готовый фон экрана остался тем же (пересчёта масштаба нет).
	_, deskBefore, _ := wallState(w)
	cfg2 := cfg
	_ = cfg2
	w.cfg.WindowRect = func() (image.Rectangle, image.Rectangle, error) {
		return screen, image.Rect(0, 0, 40, 20), nil
	}
	w.updateWindowRect()
	_, deskAfter, known := wallState(w)
	require.True(t, known)
	require.True(t, deskBefore == deskAfter,
		"фон экрана пересчитываться не должен")

	got = drawBackdropForTest(t, w, 40, 20)
	require.Equal(t, color.RGBA{R: 255, A: 255}, got.RGBAAt(5, 5),
		"после перемещения окна виден другой участок фона")
}

// drawBackdropForTest рисует ТОЛЬКО слой подложки (без фона темы).
//
// Тесты размещения обоев не должны зависеть от прозрачности: при opacity
// 1.0 фон темы полностью закрывает подложку (баг 0026), и проверять
// вырезку/масштаб по кадру нельзя.
func drawBackdropForTest(t *testing.T, w *Terminal, width, height int) *image.RGBA {
	t.Helper()
	// Как и в drawFrame: сначала перечитываем положение окна на экране,
	// иначе подложка раскладывается «заполнить окно».
	w.updateWindowRect()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	require.True(t, w.drawWallpaper(img), "подложка должна быть нарисована")
	return img
}

// Test_Terminal_WallpaperPixelsCrop - регресс бага 0010: снимок экрана
// вырезается 1:1 по положению окна, а не масштабируется целиком.
func Test_Terminal_WallpaperPixelsCrop(t *testing.T) {
	// Снимок «экрана» 200x200: чёрный фон и белый прямоугольник
	// 40x20 ровно там, где стоит окно.
	snap := image.NewRGBA(image.Rect(0, 0, 200, 200))
	draw.Draw(snap, snap.Bounds(), image.NewUniform(color.RGBA{A: 255}),
		image.Point{}, draw.Src)
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	draw.Draw(snap, image.Rect(80, 90, 120, 110), image.NewUniform(white),
		image.Point{}, draw.Src)

	cfg := DefaultConfig()
	cfg.Wallpaper = snap
	cfg.WallpaperMode = WallpaperPixels
	cfg.Opacity = 1
	cfg.WallpaperDarken = 0
	screen := image.Rect(0, 0, 200, 200)
	cfg.WindowRect = func() (image.Rectangle, image.Rectangle, error) {
		return screen, image.Rect(80, 90, 120, 110), nil
	}
	w, _ := newTestTerminal(t, 20, 5, cfg)

	got := drawBackdropForTest(t, w, 40, 20)
	require.Equal(t, white, got.RGBAAt(20, 10),
		"подложка должна быть вырезана 1:1 из-под окна")
	require.Equal(t, white, got.RGBAAt(39, 19))
	// При масштабировании (старое поведение) углы окна приходились бы
	// на чёрный фон снимка.
	require.NotEqual(t, color.RGBA{A: 255}, got.RGBAAt(39, 19))
}

// Test_Terminal_WallpaperWithoutPosition - без положения окна
// (Wayland, другая ОС) подложка не ломается: остаётся прежнее
// поведение - картинка заполняет окно, предупреждение выводится один
// раз.
func Test_Terminal_WallpaperWithoutPosition(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Wallpaper = markImage()
	cfg.WallpaperMode = WallpaperDesktop
	cfg.Opacity = 1
	cfg.WallpaperDarken = 0
	cfg.WindowRect = func() (image.Rectangle, image.Rectangle, error) {
		return image.Rectangle{}, image.Rectangle{}, ErrUnsupportedPlatform
	}
	w, _ := newTestTerminal(t, 20, 5, cfg)
	w.updateWindowRect()
	_, desk, known := wallState(w)
	require.False(t, known, "положение окна неизвестно")
	require.Nil(t, desk)

	got := drawBackdropForTest(t, w, 40, 20)
	// Окно целиком заполнено подложкой (красный квадрант в левом
	// верхнем углу при масштабировании «заполнить окно»).
	require.Equal(t, color.RGBA{R: 255, A: 255}, got.RGBAAt(5, 5))
}

// Test_Terminal_WallpaperRasterSize - размер подготовленной подложки
// равен размеру РАСТРА (пикселей), а не логическому размеру виджета:
// иначе на HiDPI подложка покрывала лишь часть окна (баг 0010).
func Test_Terminal_WallpaperRasterSize(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Wallpaper = image.NewRGBA(image.Rect(0, 0, 900, 600))
	// При opacity 1.0 подложка не рисуется (баг 0026): нужен видимый фон.
	cfg.Opacity = 0.5
	w, _ := newTestTerminal(t, 20, 5, cfg)

	// Растр вдвое больше логического размера (масштаб экрана 2).
	w.drawFrame(360, 200)
	win, _, _ := wallState(w)
	require.NotNil(t, win)
	require.Equal(t, 360, win.Bounds().Dx())
	require.Equal(t, 200, win.Bounds().Dy())

	// После изменения размера растра подложка пересчитывается.
	w.drawFrame(180, 100)
	win, _, _ = wallState(w)
	require.Equal(t, 180, win.Bounds().Dx())
	require.Equal(t, 100, win.Bounds().Dy())
}

// Test_Terminal_WallpaperScreenCached - фон экрана готовится один раз
// на размер экрана: перерисовка и изменение размера окна не должны
// масштабировать картинку заново (иначе ресайз «жрёт» процессор).
func Test_Terminal_WallpaperScreenCached(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Wallpaper = markImage()
	cfg.WallpaperMode = WallpaperDesktop
	// Полупрозрачный фон: при opacity 1.0 подложка не рисуется вообще
	// (баг 0026), а тест про кэш фона экрана - ему нужен видимый фон.
	cfg.Opacity = 0.5
	cfg.WallpaperDarken = 0
	screen := image.Rect(0, 0, 200, 200)
	cfg.WindowRect = func() (image.Rectangle, image.Rectangle, error) {
		return screen, image.Rect(0, 0, 40, 20), nil
	}
	w, _ := newTestTerminal(t, 20, 5, cfg)
	w.drawFrame(40, 20)
	_, first, _ := wallState(w)
	require.NotNil(t, first)
	require.Equal(t, 200, first.Bounds().Dx(), "фон готовится в размере экрана")

	// Другой размер окна - тот же фон экрана.
	w.drawFrame(80, 40)
	_, second, _ := wallState(w)
	require.True(t, first == second, "фон экрана должен браться из кэша")
}

// Test_WallpaperMode_String проверяет имена режимов и стилей (для
// журнала и --verbose).
func Test_WallpaperMode_String(t *testing.T) {
	require.Equal(t, "none", WallpaperNone.String())
	require.Equal(t, "fill", WallpaperFill.String())
	require.Equal(t, "desktop", WallpaperDesktop.String())
	require.Equal(t, "pixels", WallpaperPixels.String())
	require.Equal(t, "zoomed", DesktopZoomed.String())
	require.Equal(t, "tiled", DesktopTiled.String())
	require.Equal(t, "centered", DesktopCentered.String())
	require.Equal(t, "stretched", DesktopStretched.String())
	require.Equal(t, "scaled", DesktopScaled.String())
}

// Test_Terminal_AcceptsTab - регресс бага 0016: без fyne.Tabbable Fyne
// забирает Tab себе (переход фокуса), и в программу он не попадал -
// не работало автодополнение по Tab в шелле и отступы в редакторах.
func Test_Terminal_AcceptsTab(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	// Fyne считает Tab «своим» только если виджет его не принимает.
	var tabbable fyne.Tabbable = w
	require.True(t, tabbable.AcceptsTab(),
		"терминал обязан принимать Tab, иначе Fyne уводит его в фокус")

	w.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	require.Equal(t, "\t", string(sess.Written()))

	w.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	w.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	w.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	require.Equal(t, "\t\x1b[Z", string(sess.Written()),
		"Shift+Tab - обратный переход CSI Z")
}

// Test_Terminal_OnResize - регресс бага 0016: приложение получает
// событие на КАЖДОЕ изменение размера (в том числе когда сетка не
// изменилась), чтобы подогнать окно до целых клеток после того, как
// пользователь отпустил край.
func Test_Terminal_OnResize(t *testing.T) {
	var mu sync.Mutex
	calls := 0
	cfg := DefaultConfig()
	cfg.OnResize = func() {
		mu.Lock()
		calls++
		mu.Unlock()
	}
	w, _ := newTestTerminal(t, 20, 5, cfg)
	cw, ch := w.CellSize()
	// Сначала - рост окна (сетка меняется), затем - довесок внутри той
	// же сетки (например, 3 лишних пикселя от перетаскивания края).
	w.Resize(exactSize(30, 10, cw, ch))
	w.Resize(fyne.NewSize(float32(30*cw+3), float32(10*ch)))
	mu.Lock()
	got := calls
	mu.Unlock()
	require.True(t, got >= 2,
		"OnResize должен вызываться и без смены сетки (вызовов: %d)", got)
}

// Test_Terminal_Widths проверяет, что широкие символы не ломают сетку.
func Test_Terminal_Widths(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	sess.Feed([]byte("世A\r\n"))
	waitOutput(t, w, "世 A")
	w.SelectAll()
	text := w.SelectionText()
	if text != "世 A" {
		t.Fatalf("selection = %q, want %q", text, "世 A")
	}
}

// waitModes ждёт, пока режимы терминала удовлетворят условию cond.
func waitModes(t *testing.T, w *Terminal, cond func(vt.Modes) bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if cond(w.Terminal().Modes()) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("условие по режимам не выполнилось за 1 с")
}

// waitOutput ждёт, пока в экране появится подстрока want (с таймаутом).
func waitOutput(t *testing.T, w *Terminal, want string) {
	t.Helper()
	deadline := make(chan struct{})
	go func() {
		for i := 0; i < 200; i++ {
			if want == "" || strings.Contains(w.Terminal().ScreenText(), want) {
				close(deadline)
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		close(deadline)
	}()
	<-deadline
}

// resizeRec - сеанс, запоминающий вызовы Resize (регресс-тест бага 0001).
type resizeRec struct {
	*PipeSession
	mu    sync.Mutex
	sizes [][2]int
}

// Resize запоминает размер и передаёт его в PipeSession.
func (r *resizeRec) Resize(cols, rows int) error {
	r.mu.Lock()
	r.sizes = append(r.sizes, [2]int{cols, rows})
	r.mu.Unlock()
	return r.PipeSession.Resize(cols, rows)
}

// last возвращает последний запрошенный размер (-1,-1 если не было).
func (r *resizeRec) last() [2]int {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.sizes) == 0 {
		return [2]int{-1, -1}
	}
	return r.sizes[len(r.sizes)-1]
}

// Test_Terminal_InitialSizeNoShrink - регресс бага 0001: виджет не должен
// «сжимать» pty до 80x24 при первой раскладке Fyne.
//
// Сценарий дефекта: движок создан 100x30, окно ещё не получило размер,
// первая раскладка идёт по MinSize (80x24) и уменьшает pty; программа
// (mc) стартует между двумя ресайзами, получает 80x24, а SIGWINCH после
// возврата к 100x30 теряется - полноэкранное приложение рисует в старом
// размере и остаётся «съехавшим».
func Test_Terminal_InitialSizeNoShrink(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(100, 30)
	require.NoError(t, err)

	w, err := NewTerminal(Config{Terminal: term, Scrollback: 100})
	require.NoError(t, err)

	// Минимальный размер обязан соответствовать исходной сетке 100x30,
	// иначе Fyne сначала выставит окну 80x24.
	w.Resize(w.MinSize())
	cols, rows := w.GridSize()
	require.Equal(t, 100, cols, "первая раскладка не должна менять сетку")
	require.Equal(t, 30, rows)

	// Сеанс, подключённый после установки размера окна, получает 100x30.
	sess := &resizeRec{PipeSession: NewPipeSession(100, 30)}
	w.SetSession(sess)
	require.Equal(t, [2]int{100, 30}, sess.last())

	// Повторная раскладка того же размера не должна слать лишний Resize.
	w.Resize(w.MinSize())
	require.Equal(t, [2]int{100, 30}, sess.last())
	require.Equal(t, 1, len(sess.sizes), "лишних SIGWINCH быть не должно")
}

// Test_Terminal_SetSessionPump проверяет, что SetSession запускает чтение вывода.
func Test_Terminal_SetSessionPump(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(40, 6)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, Scrollback: 100})
	require.NoError(t, err)

	sess := NewPipeSession(40, 6)
	w.SetSession(sess)
	sess.Feed([]byte("hello-from-session"))
	waitOutput(t, w, "hello-from-session")
	require.Contains(t, w.Terminal().ScreenText(), "hello-from-session")
}

// Test_Terminal_Scale проверяет пересчёт метрик при масштабе экрана
// (HiDPI): Fyne отдаёт генератору растра пиксели, сетка считается в
// единицах Fyne.
func Test_Terminal_Scale(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(40, 12)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term, Scrollback: 100})
	require.NoError(t, err)
	w.Resize(fyne.NewSize(400, 252)) // 40x12 клеток по 10x21

	cw1, ch1 := w.CellSize()
	require.True(t, cw1 > 0 && ch1 > 0)

	// Имитируем масштаб 2x (device pixel ratio).
	w.SetPixelScale(2)
	if w.scale != 2.0 {
		t.Fatalf("scale = %v, want 2.0 (pxCellW=%v size=%v)", w.scale, w.pxCellW, w.Size())
	}

	cw2, ch2 := w.CellSize()
	// Логический размер клетки не изменился (сетка остаётся 40x12),
	// а пиксельный - удвоился.
	// Логические метрики почти не меняются (допуск - округление
	// хинтинга: при 2x глиф бывает 21px вместо 20).
	if math.Abs(cw2-cw1) > 1.0 || math.Abs(ch2-ch1) > 1.0 {
		t.Fatalf("логические метрики изменились: %vx%v -> %vx%v", cw1, ch1, cw2, ch2)
	}
	// Пиксельные метрики ≈ логические × 2.
	if w.pxCellW < cw2*1.8 || w.pxCellW > cw2*2.2 {
		t.Fatalf("pxCellW = %v, want ~%v", w.pxCellW, cw2*2)
	}
	if w.pxCellH < ch2*1.8 || w.pxCellH > ch2*2.2 {
		t.Fatalf("pxCellH = %v, want ~%v", w.pxCellH, ch2*2)
	}
}

// Test_Terminal_ResizeHint - регресс SPEC W9: плашка с размером
// появляется после изменения размера и гаснет по таймеру.
func Test_Terminal_ResizeHint(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	term, err := vt.New(40, 12)
	require.NoError(t, err)
	w, err := NewTerminal(Config{
		Terminal:        term,
		Scrollback:      100,
		ResizeIndicator: true,
		ResizeHintDelay: 50 * time.Millisecond,
	})
	require.NoError(t, err)

	// До изменения размера плашки нет.
	require.False(t, w.hintActive())

	// Меняем размер окна: 40x12 -> 60x18 клеток.
	w.Resize(fyne.NewSize(float32(60*10), float32(18*21)))
	require.True(t, w.hintActive(), "плашка должна появиться после ресайза")

	// Через паузу плашка гаснет.
	time.Sleep(80 * time.Millisecond)
	require.False(t, w.hintActive())

	// Отключённая настройкой плашка не появляется.
	w.cfg.ResizeIndicator = false
	w.Resize(fyne.NewSize(float32(70*10), float32(20*21)))
	require.False(t, w.hintActive())
}

// Test_Terminal_SmallSize - регресс бага 0002: минимальный размер окна
// определяется исходной сеткой, поэтому допустим и 1x1.
func Test_Terminal_SmallSize(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	for _, sz := range [][2]int{{1, 1}, {2, 1}, {1, 3}, {3, 2}} {
		term, err := vt.New(sz[0], sz[1])
		require.NoError(t, err)
		w, err := NewTerminal(Config{Terminal: term, Scrollback: 10})
		require.NoError(t, err)

		cw, ch := w.CellSize()
		min := w.MinSize()
		wantW := float32(float64(sz[0]) * cw)
		wantH := float32(float64(sz[1]) * ch)
		if math.Abs(float64(min.Width-wantW)) > 0.5 || math.Abs(float64(min.Height-wantH)) > 0.5 {
			t.Fatalf("сетка %dx%d: MinSize = %vx%v, want %vx%v",
				sz[0], sz[1], min.Width, min.Height, wantW, wantH)
		}
	}
}

// absFloat64 возвращает модуль числа (для проверок с плавающей точкой).
func absFloat64(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// exactSize собирает точный размер из сетки и метрик клетки.
func exactSize(cols, rows int, cw, ch float64) fyne.Size {
	return fyne.NewSize(float32(float64(cols)*cw), float32(float64(rows)*ch))
}

// Test_Premul проверяет перевод цвета темы в премультиплированный вид.
func Test_Premul(t *testing.T) {
	// Непрозрачные цвета не меняются.
	require.Equal(t, color.RGBA{R: 7, G: 11, B: 15, A: 0xff},
		premul(color.RGBA{R: 7, G: 11, B: 15, A: 0xff}))
	// Полупрозрачный: каналы уменьшаются вместе с альфой (контракт
	// color.RGBA - premultiplied), иначе draw нарисует цвет полностью ярким.
	require.Equal(t, color.RGBA{R: 3, G: 5, B: 7, A: 0x7f},
		premul(color.RGBA{R: 7, G: 11, B: 15, A: 0x7f}))
	// Выделение темы (0x66A8322A) - R=0xA8, A=0x66.
	sel := premul(color.RGBA{R: 0xa8, G: 0x32, B: 0x2a, A: 0x66})
	require.Equal(t, uint8(0x66), sel.A)
	require.True(t, sel.R < 0xa8 && sel.G < 0x32 && sel.B < 0x2a)
}

// Test_Terminal_OpacityBlendsDarkWallpaper - регресс бага 0012:
// полупрозрачный фон темы рисовался НЕпрозрачным (альфа 0.5 игнорировалась,
// т.к. color.RGBA требует премультиплицированных каналов), поэтому поверх
// тёмной подложки псевдопрозрачность не давала никакого эффекта.
func Test_Terminal_OpacityBlendsDarkWallpaper(t *testing.T) {
	cfg := DefaultConfig()
	// Непрозрачная чёрная подложка: смешение даёт ~половину фона темы.
	black := image.NewRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(black, black.Bounds(), image.NewUniform(color.RGBA{A: 0xff}), image.Point{}, draw.Src)
	cfg.Wallpaper = black
	cfg.Opacity = 0.5
	cfg.WallpaperDarken = 0
	// Тема с непустым фоном: у classic (умолчание) фон чёрный, и на
	// чёрной подложке проверка смешения вырождается в «чёрное на
	// чёрном».
	cfg.Theme, _ = vt.BuiltinTheme("dark")
	w, _ := newTestTerminal(t, 20, 5, cfg)

	img := w.drawFrame(40, 20).(*image.RGBA)
	bg := w.cfg.Theme.Background
	got := img.RGBAAt(20, 10) // клетка (1,0): не курсор
	require.Equal(t, uint8(0xff), got.A)
	// 0.5*Background + 0.5*чёрный (допуск на округление).
	for i, pair := range [][2]uint8{{bg.R, got.R}, {bg.G, got.G}, {bg.B, got.B}} {
		want := int(pair[0]) / 2
		diff := int(pair[1]) - want
		require.True(t, diff >= -2 && diff <= 2,
			"channel %d: got %d, want ~%d (фон темы %v, подложка чёрная)",
			i, pair[1], want, bg)
	}
	require.NotEqual(t, bg, got, "фон не должен быть полностью непрозрачным")
}

// Test_Terminal_SelectionVisible - выделение рисуется цветом
// SelectionVisible темы (не сырым полупрозрачным Selection): бледное
// выделение доводится до ИЗМЕРИМОГО контраста WCAG 2.1 (>= 3:1 к фону,
// SPEC W5). Регресс бага 0012 (альфа не учитывалась) сохраняется: цвет
// фона клетки - ровно один цвет темы, а не «сырые» каналы Selection.
func Test_Terminal_SelectionVisible(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Opacity = 1
	cfg.WallpaperDarken = 0
	// Полупрозрачное выделение - свойство конкретной темы (у classic,
	// темы по умолчанию, выделение непрозрачное - инверсия), поэтому
	// регресс 0012 проверяется на теме dark.
	cfg.Theme, _ = vt.BuiltinTheme("dark")
	w, _ := newTestTerminal(t, 20, 5, cfg)
	th := w.cfg.Theme
	require.True(t, th.Selection.A < 0xff, "у темы полупрозрачное выделение")

	sess := w.sess.(*recSession)
	sess.Feed([]byte("SELECT ME"))
	waitOutput(t, w, "SELECT ME")
	w.SelectAll()
	img := w.drawFrame(40, 20).(*image.RGBA)
	got := img.RGBAAt(2, 2) // внутри выделения, но не на глифе
	require.Equal(t, uint8(0xff), got.A)

	want := th.SelectionVisible()
	require.Equal(t, want.R, got.R, "канал R")
	require.Equal(t, want.G, got.G, "канал G")
	require.Equal(t, want.B, got.B, "канал B")
	require.True(t, vt.ContrastRatio(want, th.BackgroundColor()) >=
		vt.SelectionMinContrast,
		"фон выделения виден на фоне (WCAG 3:1)")
}

// Test_Terminal_OpacityActions - горячие клавиши прозрачности (SPEC W7):
// шаг, ограничения, сброс к стартовому значению и обратный вызов
// приложения (по нему догружается подложка).
func Test_Terminal_OpacityActions(t *testing.T) {
	var mu sync.Mutex
	var seen []float64
	cfg := DefaultConfig()
	cfg.Opacity = 0.5
	// Плашка прозрачности показывается только при включённом индикаторе
	// (в приложении его включает cterm по настройке window.resize-indicator).
	cfg.ResizeIndicator = true
	cfg.OnOpacityChange = func(v float64) {
		mu.Lock()
		seen = append(seen, v)
		mu.Unlock()
	}
	w, _ := newTestTerminal(t, 20, 5, cfg)

	require.Equal(t, 0.5, w.Opacity(), "стартовая прозрачность из конфигурации")

	require.True(t, w.OpacityDecrease())
	require.Equal(t, 0.45, w.Opacity(), "шаг 5%: 0.5-0.05")
	require.True(t, w.OpacityIncrease())
	require.True(t, w.OpacityIncrease())
	require.Equal(t, 0.55, w.Opacity(), "шаг 5%: 0.45+0.05+0.05")

	// Сброс - к значению, с которым терминал запущен.
	require.True(t, w.OpacityReset())
	require.Equal(t, 0.5, w.Opacity())

	// Ограничения: не прозрачнее MinOpacity (0 - полностью прозрачный
	// фон) и не плотнее 1.0; шаг 5%.
	for i := 0; i < 40; i++ {
		w.OpacityDecrease()
	}
	require.Equal(t, MinOpacity, w.Opacity())
	require.Equal(t, 0.0, w.Opacity())
	for i := 0; i < 20; i++ {
		w.OpacityIncrease()
	}
	require.Equal(t, MaxOpacity, w.Opacity())
	require.False(t, w.OpacityIncrease(), "выше 1.0 прозрачности нет")

	// На максимуме непрозрачности плашка показывает «прозрачность 0%».
	w.mu.Lock()
	line1 := w.hint.line1
	w.mu.Unlock()
	require.Equal(t, "transparency 0%", line1)

	mu.Lock()
	got := append([]float64(nil), seen...)
	mu.Unlock()
	require.True(t, len(got) > 2, "OnOpacityChange должен вызываться")
	require.Equal(t, MaxOpacity, got[len(got)-1])
}

// Test_Terminal_OpacityBinding - сочетание Ctrl+Shift+, уменьшает
// прозрачность и НЕ уходит программе (стрелки заняты размером плиток).
func Test_Terminal_OpacityBinding(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Opacity = 1
	w, sess := newTestTerminal(t, 20, 5, cfg)
	w.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyComma,
		Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift})
	require.True(t, w.Opacity() < 1, "прозрачность должна уменьшиться")
	require.Equal(t, 0, len(sess.Written()),
		"сочетание прозрачности не должно уходить программе")
}

// Test_Keybindings_OpacityDefaults - сочетания прозрачности по умолчанию
// (их можно переназначить или отключить пустым списком).
func Test_Keybindings_OpacityDefaults(t *testing.T) {
	def := DefaultKeybindings()
	require.Equal(t, 1, len(def.OpacityUp))
	require.Equal(t, "Ctrl+Shift+.", def.OpacityUp[0].String())
	require.Equal(t, "Ctrl+Shift+,", def.OpacityDown[0].String())
	require.Equal(t, "Ctrl+Shift+;", def.OpacityReset[0].String())
}

// Test_FormatTransparency - плашка показывает ПРОЗРАЧНОСТЬ: 0% -
// непрозрачный фон (по умолчанию), 100% - полностью прозрачный
// (баг 0033: обратная шкала путала).
func Test_FormatTransparency(t *testing.T) {
	require.Equal(t, "transparency 0%", formatTransparency(1.0))
	require.Equal(t, "transparency 15%", formatTransparency(0.85))
	require.Equal(t, "transparency 80%", formatTransparency(0.2))
	require.Equal(t, "transparency 100%", formatTransparency(-1),
		"вне диапазона зажимается")
	require.Equal(t, "transparency 0%", formatTransparency(2))
}

// Test_Terminal_OpaqueHidesWallpaper - регресс бага 0026: при opacity
// 1.0 (100%) фон темы должен быть НЕПРОЗРАЧНЫМ, а подложка не видна.
// Раньше обои рисовались всегда, а фон темы клался сверху только при
// opacity < 1: получалось наоборот - 100% выглядело как полная
// прозрачность, а 90% как максимальное затемнение.
func Test_Terminal_OpaqueHidesWallpaper(t *testing.T) {
	white := image.NewRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(white, white.Bounds(), image.NewUniform(color.RGBA{
		R: 255, G: 255, B: 255, A: 255}), image.Point{}, draw.Src)

	cfg := DefaultConfig()
	cfg.Wallpaper = white
	cfg.Opacity = 1
	cfg.WallpaperDarken = 0
	w, _ := newTestTerminal(t, 20, 5, cfg)
	bg := w.cfg.Theme.Background

	got := w.drawFrame(40, 20).(*image.RGBA)
	// Клетка (1,0) - не курсор и без текста: там чистый фон.
	px := got.RGBAAt(20, 10)
	require.Equal(t, uint8(0xff), px.A)
	require.Equal(t, bg.R, px.R, "100%% - фон темы, а не обои")
	require.Equal(t, bg.G, px.G)
	require.Equal(t, bg.B, px.B)

	// 90% - фон темы уже полупрозрачный: белые обои просвечивают, и
	// картинка СВЕТЛЕЕ, чем при 100% (шкала не перевёрнута).
	w.SetOpacity(0.9)
	got = w.drawFrame(40, 20).(*image.RGBA)
	darker := got.RGBAAt(20, 10)
	require.True(t, darker.R > bg.R,
		"при 90%% обои просвечивают: %v против фона %v", darker, bg)
}

// Test_Terminal_MiddleClickPaste - регресс SPEC I6: средняя кнопка мыши
// вставляет выделение (PRIMARY, а где его нет - буфер обмена). Если
// программа захватила мышь, средняя кнопка уходит ей, как и раньше.
func Test_Terminal_MiddleClickPaste(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	cfg := DefaultConfig()
	cfg.MouseReporting = true
	w, sess := newTestTerminal(t, 40, 6, cfg)

	// PRIMARY пуст: вставка берёт буфер обмена.
	oldPrimary := primaryText
	primaryText = func() string { return "" }
	t.Cleanup(func() { primaryText = oldPrimary })
	setClipboard("from-clipboard")
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)},
		Button:     desktop.MouseButtonTertiary,
	})
	require.Equal(t, "from-clipboard", string(sess.Written()),
		"средняя кнопка вставляет текст")

	// PRIMARY есть: вставляется именно он, а не CLIPBOARD.
	primaryText = func() string { return "from-primary" }
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	setClipboard("from-clipboard")
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)},
		Button:     desktop.MouseButtonTertiary,
	})
	require.Equal(t, "from-primary", string(sess.Written()),
		"средняя кнопка вставляет PRIMARY")
	primaryText = func() string { return "" }

	// Пустой буфер: вставки нет (и нет паники).
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	setClipboard("")
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)},
		Button:     desktop.MouseButtonTertiary,
	})
	require.Equal(t, 0, len(sess.Written()))

	// Программа включила отчёт мыши: средняя кнопка - событие программе,
	// а не вставка.
	setClipboard("should-not-paste")
	_, err := w.Terminal().Write([]byte("\x1b[?1000h"))
	require.NoError(t, err)
	w.Terminal().Flush()
	waitModes(t, w, func(m vt.Modes) bool { return m.MouseMode != vt.MouseOff })
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	w.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(10, 10)},
		Button:     desktop.MouseButtonTertiary,
	})
	got := string(sess.Written())
	require.NotContains(t, got, "should-not-paste",
		"при отчёте мыши средняя кнопка не вставляет")
	require.True(t, strings.HasPrefix(got, "\x1b[M") ||
		strings.HasPrefix(got, "\x1b[<"),
		"событие мыши ушло программе: %q", got)
}

// resizeCounter - сессия, считающая вызовы Resize (для проверки, что при
// смене DPI программа не получает ложный SIGWINCH).
type resizeCounter struct {
	*PipeSession
	mu   sync.Mutex
	last [2]int
	n    int
}

func (r *resizeCounter) Resize(cols, rows int) error {
	r.mu.Lock()
	r.last, r.n = [2]int{cols, rows}, r.n+1
	r.mu.Unlock()
	return r.PipeSession.Resize(cols, rows)
}

func (r *resizeCounter) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}

// Test_Terminal_RuntimeScaleKeepsGrid - TODO/баг 0007 п.6.3: смена масштаба
// экрана НА ЛЕТУ (окно переехало на монитор с другим DPI) перезагружает
// шрифты под новый масштаб, но размер окна В ЗНАКАХ сохраняется, и
// программа не получает ложный resize.
func Test_Terminal_RuntimeScaleKeepsGrid(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)
	term, err := vt.New(40, 12)
	require.NoError(t, err)
	sess := &resizeCounter{PipeSession: NewPipeSession(40, 12)}
	w, err := NewTerminal(Config{Terminal: term, Session: sess, Scrollback: 100})
	require.NoError(t, err)
	cw, ch := w.CellSize()
	w.Resize(fyne.NewSize(float32(40*cw), float32(12*ch)))
	require.Equal(t, [2]int{40, 12}, gridOf(w))

	cellW, cellH := w.CellSize()
	pxW := w.pxCellW
	fontsBefore := w.fonts
	resizesBefore := sess.count()

	// Монитор с другим DPI: 1.5x.
	w.SetPixelScale(1.5)
	require.Equal(t, 1.5, w.scale)
	require.True(t, fontsBefore != w.fonts,
		"шрифты перезагружены под новый масштаб")
	require.True(t, math.Abs(w.pxCellW-pxW*1.5) < 1.0,
		"пиксельная клетка выросла пропорционально масштабу: %v -> %v",
		pxW, w.pxCellW)
	require.Equal(t, [2]int{40, 12}, gridOf(w),
		"размер окна в знаках не изменился")
	cw2, ch2 := w.CellSize()
	require.True(t, math.Abs(cellW-cw2) < 0.01 && math.Abs(cellH-ch2) < 0.01,
		"логическая клетка не зависит от масштаба: %vx%v -> %vx%v",
		cellW, cellH, cw2, ch2)
	require.Equal(t, resizesBefore, sess.count(),
		"программа не получила ложный resize при смене DPI")

	// Возврат на прежний монитор (масштаб 1): сетка и метрики прежние.
	w.SetPixelScale(1)
	require.Equal(t, 1.0, w.scale)
	require.Equal(t, [2]int{40, 12}, gridOf(w))
	require.True(t, math.Abs(w.pxCellW-pxW) < 1.0,
		"пиксельная клетка вернулась к прежней: %v -> %v", pxW, w.pxCellW)
	require.Equal(t, resizesBefore, sess.count())
}

// gridOf возвращает сетку виджета в знаках.
func gridOf(w *Terminal) [2]int {
	c, r := w.GridSize()
	return [2]int{c, r}
}

// Test_Terminal_TapWithoutDoubleTapDelay - регресс: Terminal НЕ реализует
// fyne.DoubleTappable, иначе драйвер Fyne откладывает одиночный клик до
// истечения окна двойного клика и выбор плитки/вкладки кликом запаздывает
// (замечание пользователя 2026.11.20). Двойной клик по-прежнему выделяет
// слово, а следующий одиночный - снова только ставит фокус.
func Test_Terminal_TapWithoutDoubleTapDelay(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
	sess.Feed([]byte("hello world\r\n"))
	waitOutput(t, w, "hello world")

	if _, ok := any(w).(fyne.DoubleTappable); ok {
		t.Fatal("Terminal не должен реализовывать fyne.DoubleTappable: " +
			"Fyne отложит одиночный клик на окно двойного клика")
	}

	cw, ch := w.CellSize()
	ev := &fyne.PointEvent{Position: fyne.NewPos(
		float32(7*cw), float32(ch)/2)}

	// Одиночный клик: только фокус, без выделения и без задержки.
	w.Tapped(ev)
	require.Equal(t, "", w.SelectionText(), "одиночный клик не выделяет")

	// Второй клик в том же месте - двойной: выделяется слово.
	w.Tapped(ev)
	require.Equal(t, "world", w.SelectionText(),
		"двойной клик выделяет слово под курсором")

	// После двойного клика счёт сбрасывается: следующий клик одиночный.
	w.ClearSelection()
	w.Tapped(ev)
	require.Equal(t, "", w.SelectionText(),
		"следующий клик снова одиночный")
}

// Test_Terminal_SelectionContrast - регресс: выделение рисуется с ИЗМЕРИМО
// видимым контрастом (WCAG 2.1, SPEC W5): фон клетки выделения - это
// SelectionVisible (>= 3:1 к фону), а не полупрозрачный Selection темы
// (он был «слишком бледным», замечание пользователя 2026.11.20).
func Test_Terminal_SelectionContrast(t *testing.T) {
	th, ok := vt.BuiltinTheme("dark")
	require.True(t, ok)

	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	sess.Feed([]byte("    \r\n    "))
	waitOutput(t, w, "")
	w.SetTheme(th)
	w.SelectAll()

	cw, ch := w.CellSize()
	img := w.drawFrame(int(cw*20), int(ch*5)).(*image.RGBA)
	// Центр первой клетки: пустая клетка -> чисто фон выделения.
	x := int(cw / 2)
	y := int(ch / 2)
	got := img.RGBAAt(x, y)
	want := th.SelectionVisible()
	if got.R != want.R || got.G != want.G || got.B != want.B {
		t.Fatalf("фон выделения %v, ожидался %v (Selection темы %v)",
			got, want, th.Selection)
	}
	if vt.ContrastRatio(want, th.BackgroundColor()) <
		vt.SelectionMinContrast {
		t.Fatalf("выделение недостаточно контрастно фону")
	}
}

// Test_Terminal_PaneNumberWatermark - регресс SPEC U9: номер плитки
// рисуется в ПРАВОМ НИЖНЕМ углу поверх содержимого, размером со шрифт
// терминала и с отступом от рамки (замечания пользователя 2026.11.20), а
// при номере 0 знака нет.
func Test_Terminal_PaneNumberWatermark(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	sess.Feed([]byte("                         "))
	waitOutput(t, w, "")

	cw, ch := w.CellSize()
	draw := func() *image.RGBA {
		return w.drawFrame(int(cw*20), int(ch*5)).(*image.RGBA)
	}
	bg := w.cfg.Theme.BackgroundColor()
	// Правый нижний угол: последние ~3 клетки по каждой оси.
	different := func(img *image.RGBA) int {
		n := 0
		for y := int(ch * 2.5); y < int(ch*5)-2; y++ {
			for x := int(cw * 17); x < int(cw*20)-2; x++ {
				if c := img.RGBAAt(x, y); c != bg {
					n++
				}
			}
		}
		return n
	}
	require.Equal(t, 0, different(draw()), "без номера угол - фон")

	w.SetPaneNumber(1)
	marked := different(draw())
	require.True(t, marked > 0, "знак номера нарисован в углу")

	// Знак контрастен фону настолько, что его видно (метрика, не вкус),
	// и не крупнее шрифта терминала.
	ratio := vt.ContrastRatio(PaneNumberColor(w.cfg.Theme),
		w.cfg.Theme.BackgroundColor())
	require.True(t, ratio >= PaneNumberMinContrast,
		"контраст знака %.2f < %.1f", ratio, PaneNumberMinContrast)
	require.True(t, PaneNumberScale <= 1.0,
		"знак не должен быть крупнее шрифта терминала")

	// Снятие номера возвращает чистый угол.
	w.SetPaneNumber(0)
	require.Equal(t, 0, different(draw()), "номер снят - угол снова фон")
}

// Test_Terminal_GridPadding - утверждённое правило 2026.11.21: сетка
// центрируется в площади виджета (остаток меньше клетки делится поровну),
// координаты мыши учитывают отступ.
func Test_Terminal_GridPadding(t *testing.T) {
	term, err := vt.New(10, 5)
	require.NoError(t, err)
	w, err := NewTerminal(Config{Terminal: term})
	require.NoError(t, err)
	cw, ch := w.CellSize()
	// Площадь с запасом: 10 клеток + 8 px, 5 строк + 6 px.
	padW := cw*10 + 8
	padH := ch*5 + 6
	w.Resize(fyne.NewSize(float32(padW), float32(padH)))

	px, py := w.gridPadding()
	if px < 3.4 || px > 4.6 {
		t.Fatalf("padX=%v, ждали ~4", px)
	}
	if py < 2.4 || py > 3.6 {
		t.Fatalf("padY=%v, ждали ~3", py)
	}

	// Точка в первой клетке с учётом отступа - (0,0).
	x, y := w.pointToCell(fyne.NewPos(float32(px+1), float32(py+1)))
	require.Equal(t, 0, x)
	require.Equal(t, 0, y)
	// Точка левее сетки (в поле) - тоже (0,0), без отрицательных клеток.
	x, y = w.pointToCell(fyne.NewPos(1, 1))
	require.Equal(t, 0, x)
	require.Equal(t, 0, y)
}

// rowTextTest читает текст строки видимого экрана (для проверок ниже).
func rowTextTest(w *Terminal, y int) string {
	cols, _ := w.Terminal().Size()
	out := make([]rune, 0, cols)
	for x := 0; x < cols; x++ {
		c := w.cellAt(x, y)
		r := c.R
		if r == 0 {
			break
		}
		out = append(out, r)
	}
	return string(out)
}

// Test_Terminal_AnchorBottomOnGrow - регресс баг 0117/0118 (BUGS.txt):
// при РОСТЕ видимой области (свёрнутая клавиатура, клавиши ниже, шрифт
// мельче) последняя строка должна остаться у нижнего края, а добавленная
// высота — заполниться предысторией. Раньше вид оставался на «живом»
// экране и под приглашением появлялись пустые строки, хотя история была.
func Test_Terminal_AnchorBottomOnGrow(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	// 60 строк без завершающего перевода строки: курсор на последней.
	for i := 0; i < 60; i++ {
		if i > 0 {
			sess.Feed([]byte("\r\n"))
		}
		sess.Feed([]byte("line-" + strconv.Itoa(i)))
	}
	waitOutput(t, w, "line-59")
	require.True(t, w.Terminal().ScrollbackLen() > 0, "история есть")

	// Исходно: вид на «живом» экране, последняя строка — line-59.
	require.Equal(t, 0, w.ScrollOffset())
	require.Equal(t, "line-59", rowTextTest(w, w.rows-1))

	// Видимая область выросла в 2 раза (клавиатура свёрнута).
	w.resizeToPixels(int(float64(w.cols)*w.cellW),
		int(float64(2*w.rows)*w.cellH))

	require.True(t, w.rows > 5, "строк стало больше: %d", w.rows)
	require.True(t, w.ScrollOffset() > 0,
		"вид сдвинут в историю, чтобы низ остался у края")
	require.Equal(t, "line-59", rowTextTest(w, w.rows-1),
		"последняя строка осталась у нижнего края")
	require.True(t, len(rowTextTest(w, 0)) > 0,
		"добавленная высота заполнена предысторией")
}

// Test_Terminal_AnchorBottomAltScreen - в alternate screen истории нет:
// рост области не сдвигает вид (иначе mc/vim «уехали» бы вверх).
func Test_Terminal_AnchorBottomAltScreen(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	// alternate screen включаем прямо в движке (лента сеанса тут не нужна).
	_, err := w.Terminal().Write([]byte("\x1b[?1049h"))
	require.NoError(t, err)
	w.Terminal().Flush()
	require.True(t, w.Terminal().Modes().AltScreen)
	w.resizeToPixels(int(float64(w.cols)*w.cellW),
		int(float64(2*w.rows)*w.cellH))
	require.Equal(t, 0, w.ScrollOffset(),
		"на alternate screen вид не сдвигается в историю")
}

// Test_Terminal_AnchorBottomOnShrink - регресс баг 0117: если вид у
// нижней границы, то при УМЕНЬШЕНИИ высоты (показана клавиатура, клавиши
// выше, шрифт крупнее, плитка меньше) последняя строка тоже должна
// оставаться у нижнего края — иначе приглашение уезжало выше, а внизу
// оставались строки истории (пользователь: «нижняя строка не прилипает»).
func Test_Terminal_AnchorBottomOnShrink(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	for i := 0; i < 60; i++ {
		if i > 0 {
			sess.Feed([]byte("\r\n"))
		}
		sess.Feed([]byte("line-" + strconv.Itoa(i)))
	}
	waitOutput(t, w, "line-59")

	// Выросли: низ прилип, добавленная высота — из истории.
	w.resizeToPixels(int(float64(w.cols)*w.cellW),
		int(float64(2*w.rows)*w.cellH))
	require.True(t, w.ScrollOffset() > 0)
	require.Equal(t, "line-59", rowTextTest(w, w.rows-1))
	grown := w.ScrollOffset()

	// Уменьшились обратно: последняя строка — СНОВА у нижнего края.
	w.resizeToPixels(int(float64(w.cols)*w.cellW),
		int(float64(5)*w.cellH))
	require.True(t, w.ScrollOffset() < grown,
		"смещение уменьшилось вместе с высотой: %d vs %d",
		w.ScrollOffset(), grown)
	require.Equal(t, "line-59", rowTextTest(w, w.rows-1),
		"низ снова у нижней границы")

	// Цикл «больше/меньше» несколько раз — низ не «уплывает».
	for i := 0; i < 3; i++ {
		w.resizeToPixels(int(float64(w.cols)*w.cellW),
			int(float64(12)*w.cellH))
		require.Equal(t, "line-59", rowTextTest(w, w.rows-1))
		w.resizeToPixels(int(float64(w.cols)*w.cellW),
			int(float64(5)*w.cellH))
		require.Equal(t, "line-59", rowTextTest(w, w.rows-1))
	}
}

// Test_Terminal_AnchorBottomTile - регресс баг 0117 для ПЛИТОК: изменение
// размера плитки (клавиатура, границы, окно) не должно «отрывать» низ.
func Test_Terminal_AnchorBottomTile(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	for i := 0; i < 100; i++ {
		if i > 0 {
			sess.Feed([]byte("\r\n"))
		}
		sess.Feed([]byte("tile-" + strconv.Itoa(i)))
	}
	waitOutput(t, w, "tile-99")
	// Плитка маленькая -> выросла (клавиатура свёрнута) -> снова меньше.
	w.resizeToPixels(int(float64(w.cols)*w.cellW),
		int(float64(7)*w.cellH))
	w.resizeToPixels(int(float64(w.cols)*w.cellW),
		int(float64(3)*w.cellH))
	require.Equal(t, "tile-99", rowTextTest(w, w.rows-1),
		"в плитке низ тоже прилипает")
}

// Test_Terminal_AnchorKeptOnInput - регресс баг 0117 (дополнение
// пользователя: «при возврате фокуса появляются ПУСТЫЕ строки после
// курсора»): ввод (символ, служебная клавиша, вставка) не должен сбрасывать
// «прилипание» низа в простое смещение 0 — иначе под приглашением снова
// появлялись пустые строки.
func Test_Terminal_AnchorKeptOnInput(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	for i := 0; i < 60; i++ {
		if i > 0 {
			sess.Feed([]byte("\r\n"))
		}
		sess.Feed([]byte("line-" + strconv.Itoa(i)))
	}
	waitOutput(t, w, "line-59")
	w.resizeToPixels(int(float64(w.cols)*w.cellW),
		int(float64(2*w.rows)*w.cellH))
	require.True(t, w.ScrollOffset() > 0)
	require.Equal(t, "line-59", rowTextTest(w, w.rows-1))

	// Ввод символа: низ остаётся прижатым к последней строке.
	w.TypedRune('x')
	require.True(t, w.ScrollOffset() > 0,
		"ввод не должен возвращать вид к низу движка (пустые строки)")
	require.Equal(t, "line-59", rowTextTest(w, w.rows-1),
		"последняя строка осталась у нижнего края (без пустых строк)")

	// Служебная клавиша (стрелка) — тоже не сбрасывает якорь.
	w.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	require.True(t, w.ScrollOffset() > 0)
}

// Test_Terminal_ShiftScrollRepeat - регресс баг 0120 (уточнение
// пользователя: «Shift+Up ИНОГДА работает, похоже на гонку»): при
// АВТОПОВТОРЕ клавиши (Fyne присылает только TypedKey, без KeyDown)
// состояние Shift должно сохраняться. Раньше TypedKey в конце сбрасывал
// t.mods, и прокручивалось только первое нажатие, а повторы уходили
// программе как обычная стрелка.
func Test_Terminal_ShiftScrollRepeat(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	for i := 0; i < 60; i++ {
		sess.Feed([]byte("line\r\n"))
	}
	waitOutput(t, w, "line")

	// Shift нажат (KeyDown + TypedKey-модификатор, как у Fyne).
	w.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	w.TypedKey(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})

	// Автоповтор Up: только TypedKey, без KeyDown.
	for i := 1; i <= 3; i++ {
		w.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
		require.Equal(t, i, w.ScrollOffset(),
			"повтор Shift+Up #%d должен листать историю", i)
	}
	// Shift отпущен — обычная стрелка больше не листает.
	w.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	w.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	require.Equal(t, 0, w.ScrollOffset(), "без Shift стрелка уходит программе")
}

// Test_Terminal_ShiftScrollPhysical - регресс баг 0120 (BUGS.txt: «нажатие
// физического Shift+Up/Down, Shift+PgUp/PgDn не прокручивает историю»).
// Fyne присылает Shift ТРИЖДЫ: KeyDown (запоминаем), TypedKey (клавиша-
// модификатор), и только потом TypedKey(Up/PgUp). Раньше TypedKey(Shift)
// сбрасывал t.mods, и к моменту стрелки Shift был «отпущен» — прокрутка не
// срабатывала (тест со сразу отправленным Shift+Up этого не ловил).
func Test_Terminal_ShiftScrollPhysical(t *testing.T) {
	w, sess := newTestTerminal(t, 20, 5, DefaultConfig())
	for i := 0; i < 60; i++ {
		sess.Feed([]byte("line\r\n"))
	}
	waitOutput(t, w, "line")
	require.Equal(t, 0, w.ScrollOffset())

	// Порядок как у Fyne: Shift нажат -> TypedKey(Shift) -> клавиша ->
	// и только потом Shift отпущен (KeyUp).
	press := func(k fyne.KeyName) {
		w.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
		w.TypedKey(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
		w.TypedKey(&fyne.KeyEvent{Name: k})
		w.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	}

	press(fyne.KeyUp)
	require.Equal(t, 1, w.ScrollOffset(), "Shift+Up — на строку вверх")
	press(fyne.KeyDown)
	require.Equal(t, 0, w.ScrollOffset(), "Shift+Down — обратно к живому экрану")
	press(fyne.KeyPageUp)
	require.True(t, w.ScrollOffset() > 1, "Shift+PgUp — на страницу: %d",
		w.ScrollOffset())
	press(fyne.KeyEnd)
	require.Equal(t, 0, w.ScrollOffset(), "Shift+End — к живому экрану")
}

// Test_Terminal_CtrlASelectAll - регресс бага 0144: Fyne отдаёт Ctrl+A как
// fyne.ShortcutSelectAll, и терминал выделял ВСЁ — программа (bash/readline)
// не получала Ctrl+A («в начало строки»). Теперь Ctrl+A — обычное сочетание
// из реестра: по умолчанию «выделить всё» висит на Ctrl+Shift+A, а Ctrl+A
// уходит программе управляющим символом 0x01.
func Test_Terminal_CtrlASelectAll(t *testing.T) {
	// Реестр с обработчиками, привязанными к КОНКРЕТНОМУ виджету:
	// DefaultActions() обработчиков не содержит (их задаёт владелец).
	withActions := func() Config {
		c := DefaultConfig()
		c.Actions = NewRegistry() // заполним после создания виджета
		return c
	}
	w, sess := newTestTerminal(t, 40, 6, withActions())
	w.actions = defaultRegistry(w)
	// Вывод программы в эмулятор (не ввод!): нужен непустой экран.
	_, err := w.term.Write([]byte("hello\r\n"))
	require.NoError(t, err)
	// Буфер записи в программу очищаем.
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()

	// Ctrl+A без своего действия: в программу уходит 0x01, выделения нет.
	w.TypedShortcut(&fyne.ShortcutSelectAll{})
	require.Equal(t, "\x01", string(sess.Written()),
		"Ctrl+A должен уйти программе")
	require.Equal(t, "", w.SelectionText(), "Ctrl+A не выделяет всё")

	// Ctrl+Shift+A (привязка по умолчанию) — выделяет всё и в программу
	// ничего не пишет.
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	w.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyName("A"),
		Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift})
	require.Equal(t, "", string(sess.Written()),
		"Ctrl+Shift+A не уходит программе")
	require.NotEqual(t, "", w.SelectionText(), "Ctrl+Shift+A выделяет всё")

	// Если пользователь привязал «выделить всё» к Ctrl+A — работает он.
	cfg := withActions()
	cfg.Keybindings = Keybindings{SelectAll: []Binding{
		{Key: fyne.KeyName("A"), Mods: Modifiers{Ctrl: true}}}}
	w2, sess2 := newTestTerminal(t, 40, 6, cfg)
	reg2 := defaultRegistry(w2)
	if a := reg2.Get(ActionSelectAll); a != nil {
		a.Bindings = cfg.Keybindings.SelectAll
	}
	w2.actions = reg2
	_, err = w2.term.Write([]byte("hi\r\n"))
	require.NoError(t, err)
	sess2.mu.Lock()
	sess2.writ = nil
	sess2.mu.Unlock()
	w2.TypedShortcut(&fyne.ShortcutSelectAll{})
	require.Equal(t, "", string(sess2.Written()),
		"при своей привязке Ctrl+A в программу не уходит")
	require.NotEqual(t, "", w2.SelectionText())
}

// Test_Terminal_SendKeyAppCursor - регресс бага 0145: экранная клавиатура
// должна кодировать стрелки с учётом режима прикладных клавиш (DECCKM).
// mc включает DECCKM и ждёт SS3 (ESC O A), а жёсткая CSI-последовательность
// (ESC [ A) им игнорировалась — «в mc не работают стрелки».
func Test_Terminal_SendKeyAppCursor(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())

	// Обычный режим: CSI-стрелки.
	require.True(t, w.SendKey(fyne.KeyUp, Modifiers{}))
	require.Equal(t, "\x1b[A", string(sess.Written()))

	// Программа включает DECCKM (\x1b[?1h) — терминал должен слать SS3.
	_, err := w.term.Write([]byte("\x1b[?1h"))
	require.NoError(t, err)
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	require.True(t, w.SendKey(fyne.KeyUp, Modifiers{}))
	require.Equal(t, "\x1bOA", string(sess.Written()),
		"в прикладном режиме стрелка — SS3")
	require.True(t, w.SendKey(fyne.KeyDown, Modifiers{}))
	require.Equal(t, "\x1bOA\x1bOB", string(sess.Written()))

	// Модификаторы уважаются: Ctrl+Up — CSI 1;5A (не зависит от DECCKM).
	sess.mu.Lock()
	sess.writ = nil
	sess.mu.Unlock()
	require.True(t, w.SendKey(fyne.KeyUp, Modifiers{Ctrl: true}))
	require.Equal(t, "\x1b[1;5A", string(sess.Written()))
}

// Test_Terminal_CtrlUndoRedo - регресс бага 0232: Ctrl+Z и Ctrl+Y не
// доходили до программы. Fyne отдаёт эти сочетания не нажатием клавиши, а
// готовыми shortcut'ами (fyne.ShortcutUndo/ShortcutRedo), а терминал
// разбирал только Copy/Paste/Cut/SelectAll — сочетания терялись молча: в
// оболочке не работал suspend (Ctrl+Z), в vim/mc — undo/redo. На экранной
// клавиатуре кнопки Ctrl+Z/Ctrl+Y работали: они пишут код напрямую.
func Test_Terminal_CtrlUndoRedo(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())

	w.TypedShortcut(&fyne.ShortcutUndo{})
	require.Equal(t, "\x1a", string(sess.Written()),
		"Ctrl+Z обязан уйти программе (SPEC I2)")

	sess.reset()
	w.TypedShortcut(&fyne.ShortcutRedo{})
	require.Equal(t, "\x19", string(sess.Written()),
		"Ctrl+Y обязан уйти программе (SPEC I2)")

	// Ctrl+Shift+Z в голом виджете даёт тот же управляющий код, что и
	// Ctrl+Z (Shift не меняет код, как в xterm). В приложении cterm это
	// сочетание перехватывает ДЕЙСТВИЕ «зум плитки» (cterm/layout.go) и
	// до виджета оно не доходит.
	sess.reset()
	w.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyName("Z"),
		Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift})
	require.Equal(t, "\x1a", string(sess.Written()),
		"Ctrl+Shift+Z в виджете — тот же 0x1a")

	// Ctrl+V с пустым буфером тоже не должен исчезать: вставлять нечего -
	// уходит управляющий код 0x16, как в xterm.
	setClipboard("")
	sess.reset()
	w.TypedShortcut(&fyne.ShortcutPaste{})
	require.Equal(t, "\x16", string(sess.Written()),
		"Ctrl+V с пустым буфером — 0x16")

	// Непустой буфер: вставка остаётся (паритет с Windows Terminal, план
	// 0061: cterm принимает оба семейства Ctrl+V/Ctrl+Shift+V).
	setClipboard("pasted")
	sess.reset()
	w.TypedShortcut(&fyne.ShortcutPaste{})
	require.Equal(t, "pasted", string(sess.Written()),
		"Ctrl+V при непустом буфере вставляет текст")
	setClipboard("")
}

// Test_Terminal_CtrlUndoExplicitBinding - явная привязка действия к Ctrl+Z
// имеет приоритет (как у copy на Ctrl+C, баг 0172): код в программу не
// уходит.
func Test_Terminal_CtrlUndoExplicitBinding(t *testing.T) {
	w, sess := newTestTerminal(t, 40, 6, DefaultConfig())
	w.actions = defaultRegistry(w)
	if a := w.actions.Get(ActionClear); a != nil {
		a.Bindings = []Binding{{Key: fyne.KeyName("Z"),
			Mods: Modifiers{Ctrl: true}}}
	}
	sess.Feed([]byte("screen\r\n"))
	waitOutput(t, w, "screen")
	sess.reset()
	w.TypedShortcut(&fyne.ShortcutUndo{})
	require.Equal(t, "", string(sess.Written()),
		"явная привязка очистки к Ctrl+Z: в программу не пишем")
}

// Test_Terminal_SuperDigitDoesNotLeak - решение 16.21: Super+1 выбирает
// вкладку и НЕ печатает «1» в программу. GLFW присылает TypedRune для
// печатной клавиши даже при зажатом Super; после отпускания Super
// обычная цифра снова уходит программе.
func Test_Terminal_SuperDigitDoesNotLeak(t *testing.T) {
	called := 0
	reg := NewRegistry()
	reg.Add(&Action{
		ID: "tab-select-1", Label: "Tab 1",
		Category: CategoryTab, Bindings: mustBind(t, "Super+1"),
		Handler: func() { called++ },
	})
	w, sess := newTestTerminal(t, 40, 6, Config{Actions: reg})
	t.Cleanup(func() {
		superHeld.Store(false)
		superAction.Store(false)
	})

	w.KeyDown(&fyne.KeyEvent{Name: desktop.KeySuperLeft})
	w.TypedShortcut(&desktop.CustomShortcut{
		KeyName: fyne.Key1, Modifier: fyne.KeyModifierSuper,
	})
	w.TypedRune('1')
	require.Equal(t, 1, called, "Super+1 выбирает вкладку")
	require.Equal(t, 0, len(sess.Written()),
		"Super+1 не должен печатать цифру программе")

	w.KeyUp(&fyne.KeyEvent{Name: desktop.KeySuperLeft})
	w.TypedRune('1')
	require.Equal(t, "1", string(sess.Written()),
		"после отпускания Super цифра снова уходит программе")
}

// EOF: "widget_test.go"

// Test_Terminal_WallpaperMaximizeCoversScreen - U-106: при
// разворачивании окна на весь экран (maximize) подложка рабочего стола
// занимает ВСЁ окно: вырезка считается по новому положению/размеру
// окна, без масштабирования и без «чёрных» полос.
func Test_Terminal_WallpaperMaximizeCoversScreen(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Wallpaper = markImage() // 400x400: красный/зелёный/синий/белый
	cfg.WallpaperMode = WallpaperDesktop
	cfg.WallpaperStyle = DesktopZoomed
	cfg.Opacity = 1
	cfg.WallpaperDarken = 0
	screen := image.Rect(0, 0, 200, 200)
	win := image.Rect(80, 90, 180, 150)
	cfg.WindowRect = func() (image.Rectangle, image.Rectangle, error) {
		return screen, win, nil
	}
	w, _ := newTestTerminal(t, 20, 5, cfg)

	// До maximize: окно в верхней половине - видна красная часть.
	got := drawBackdropForTest(t, w, 100, 60)
	require.Equal(t, color.RGBA{R: 255, A: 255}, got.RGBAAt(5, 5))

	// WM развернул окно на весь экран: меняются И прямоугольник окна, И
	// размер виджета (как при maximize: Layout/Resize).
	w.cfg.WindowRect = func() (image.Rectangle, image.Rectangle, error) {
		return screen, screen, nil
	}
	// Resize обязан СРАЗУ перечитать положение окна (не ждать 250 мс
	// опроса), иначе первый кадр после maximize - со старой вырезкой.
	w.Resize(fyne.NewSize(200, 200))
	w.wallMu.Lock()
	winRect, known := w.winRect, w.rectKnown
	w.wallMu.Unlock()
	require.True(t, known, "положение окна известно")
	require.Equal(t, screen, winRect,
		"после Resize вырезка = весь экран (U-106)")
	got = drawBackdropForTest(t, w, 200, 200)
	// Четыре квадранта фона видны на своих местах - подложка покрывает
	// весь экран (старое/неверное вырезание дало бы полосы/сдвиг).
	require.Equal(t, color.RGBA{R: 255, A: 255}, got.RGBAAt(5, 5),
		"левый верхний квадрант")
	require.Equal(t, color.RGBA{G: 255, A: 255}, got.RGBAAt(195, 5),
		"правый верхний квадрант")
	require.Equal(t, color.RGBA{B: 255, A: 255}, got.RGBAAt(5, 195),
		"левый нижний квадрант")
	require.Equal(t, color.RGBA{R: 255, G: 255, B: 255, A: 255},
		got.RGBAAt(195, 195), "правый нижний квадрант")
}
