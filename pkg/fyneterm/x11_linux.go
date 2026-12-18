// File: "x11_linux.go"

//go:build linux

package fyneterm

import (
	"fmt"
	"image"
	"os"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// x11WindowRect - источник положения окна (подменяется в тестах).
var x11WindowRect WindowRectFunc = WindowScreenRect

// x11Client - подключение к X-серверу и разрешённые функции Xlib.
//
// Подключение открывается при первом обращении и живёт до конца работы
// процесса: опрос положения окна идёт несколько раз в секунду, и
// XOpenDisplay на каждый опрос стоил бы больше самого опроса.
type x11Client struct {
	once   sync.Once
	err    error
	mu     sync.Mutex
	dpy    uintptr
	screen int32
	root   uintptr

	// win - окно ГЛАВНОГО окна приложения (кэш). У процесса может быть
	// несколько окон (окно настроек): поиск по _NET_WM_PID находит самое
	// большое из них, и тогда подложка/позиция/состояние описывали бы
	// чужое окно, а главное окно подгонялось бы под его размер (баг 0028).
	win uintptr

	// Свойства и атомы _NET_WM_*: PID окна (поиск окна процесса) и
	// состояние окна (_NET_WM_STATE: развёрнуто/полный экран).
	atom         uintptr
	netWmName    uintptr
	icon         uintptr
	state        uintptr
	stateMaxVert uintptr
	stateMaxHorz uintptr
	stateFullscr uintptr

	xCloseDisplay         func(dpy uintptr) int32
	xDefaultScreen        func(dpy uintptr) int32
	xInitThreads          func() int32
	xRootWindow           func(dpy uintptr, screen int32) uintptr
	xInternAtom           func(dpy uintptr, name *byte, onlyIfExists int32) uintptr
	xQueryTree            func(dpy uintptr, w uintptr, root, parent *uintptr, children **uintptr, n *uint32) int32
	xGetWindowProperty    func(dpy uintptr, w uintptr, prop uintptr, offset, length int, del int32, reqType uintptr, actType *uintptr, actFmt *int32, nitems, after *uintptr, prop2 **byte) int32
	xTranslateCoordinates func(dpy uintptr, src, dst uintptr, sx, sy int32, dx, dy *int32, child *uintptr) int32
	xGetGeometry          func(dpy uintptr, d uintptr, root *uintptr, x, y *int32, w, h *uint32, bw, depth *uint32) int32
	xChangeProperty       func(dpy uintptr, w, prop, typ uintptr, format int32, mode int32, data *byte, n int32) int32
	xFlush                func(dpy uintptr) int32
	xBell                 func(dpy uintptr, percent int32) int32
	xFree                 func(ptr unsafe.Pointer) int32

	// XKB: состояние клавиатуры и символ клавиши по раскладке (баг 0227).
	// Клавиатурная группа (раскладка) - блокировка на уровне ядра
	// клавиатуры, общая для всех клиентов дисплея, поэтому своё
	// соединение видит ту же группу, что и GLFW.
	xkbGetState        func(dpy uintptr, deviceSpec uint32, state *byte) int32
	xkbKeycodeToKeysym func(dpy uintptr, keycode uint32, group int32, level int32) uintptr
}

// x11 удерживает единственное подключение к X-серверу.
var x11 x11Client

// xaCardinal - предопределённый атом XA_CARDINAL (формат 32 бита).
const xaCardinal = 6

// bell подаёт звуковой сигнал X11 (XBell).
//
// Соединение с X-сервером общее (x11), но вызов сериализуется тем же
// мьютексом, что и остальные запросы: Xlib не безопасен для
// параллельных вызовов.
func (c *x11Client) bell(percent int) bool {
	if err := c.connect(); err != nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.xBell(c.dpy, int32(percent))
	c.xFlush(c.dpy)
	return true
}

// WindowScreenRect возвращает прямоугольник экрана и прямоугольник окна
// терминала в ПИКСЕЛЯХ экрана (Linux/X11, без CGO).
//
// Окно находится по свойству _NET_WM_PID (его ставит GLFW при создании
// окна): так подложка псевдопрозрачности выравнивается с настоящим фоном
// рабочего стола - видна та его часть, которая скрыта под окном, а не
// весь wallpaper, ужатый в окно.
func WindowScreenRect() (image.Rectangle, image.Rectangle, error) {
	if err := x11.connect(); err != nil {
		return image.Rectangle{}, image.Rectangle{}, err
	}
	x11.mu.Lock()
	defer x11.mu.Unlock()

	var gr uintptr
	var gx, gy int32
	var gw, gh, gbw, gdepth uint32
	if x11.xGetGeometry(x11.dpy, x11.root, &gr, &gx, &gy, &gw, &gh,
		&gbw, &gdepth) == 0 {
		return image.Rectangle{}, image.Rectangle{}, fmt.Errorf(
			"%w: cannot read root window geometry", ErrUnsupportedPlatform)
	}
	screen := image.Rect(0, 0, int(gw), int(gh))

	win, ok := x11.mainWindow()
	if !ok {
		return image.Rectangle{}, image.Rectangle{}, fmt.Errorf(
			"%w: _NET_WM_PID=%d", ErrNoWindow, os.Getpid())
	}
	rect, ok := x11.windowGeometry(win)
	if !ok {
		return image.Rectangle{}, image.Rectangle{}, fmt.Errorf(
			"%w: cannot read window geometry", ErrUnsupportedPlatform)
	}
	return screen, rect, nil
}

// connect открывает подключение и разрешает функции Xlib (один раз).
func (c *x11Client) connect() error {
	c.once.Do(func() {
		var lib uintptr
		for _, name := range []string{"libX11.so.6", "libX11.so"} {
			l, err := purego.Dlopen(name, purego.RTLD_NOW)
			if err == nil {
				lib = l
				break
			}
		}
		if lib == 0 {
			c.err = fmt.Errorf("%w: libX11 not found", ErrUnsupportedPlatform)
			return
		}
		purego.RegisterLibFunc(&c.xCloseDisplay, lib, "XCloseDisplay")
		purego.RegisterLibFunc(&c.xDefaultScreen, lib, "XDefaultScreen")
		purego.RegisterLibFunc(&c.xInitThreads, lib, "XInitThreads")
		c.xInitThreads()
		purego.RegisterLibFunc(&c.xRootWindow, lib, "XRootWindow")
		purego.RegisterLibFunc(&c.xInternAtom, lib, "XInternAtom")
		purego.RegisterLibFunc(&c.xQueryTree, lib, "XQueryTree")
		purego.RegisterLibFunc(&c.xGetWindowProperty, lib, "XGetWindowProperty")
		purego.RegisterLibFunc(&c.xTranslateCoordinates, lib, "XTranslateCoordinates")
		purego.RegisterLibFunc(&c.xGetGeometry, lib, "XGetGeometry")
		purego.RegisterLibFunc(&c.xFree, lib, "XFree")
		purego.RegisterLibFunc(&c.xChangeProperty, lib, "XChangeProperty")
		purego.RegisterLibFunc(&c.xFlush, lib, "XFlush")
		purego.RegisterLibFunc(&c.xBell, lib, "XBell")
		purego.RegisterLibFunc(&c.xkbGetState, lib, "XkbGetState")
		purego.RegisterLibFunc(&c.xkbKeycodeToKeysym, lib, "XkbKeycodeToKeysym")

		// Ошибки Xlib не должны завершать процесс: по умолчанию обработчик
		// Xlib печатает сообщение и вызывает exit(1). А мы опрашиваем окно,
		// которое могло исчезнуть (закрытие терминала, завершение сеанса):
		// XGetGeometry по уничтоженному окну даёт BadDrawable, и процесс
		// умирал с кодом 1 (баг 0045). Свой обработчик просто игнорирует
		// такие ошибки - вызывающие получают ErrNoWindow/ошибку операции.
		var xSetErrorHandler func(handler uintptr) uintptr
		purego.RegisterLibFunc(&xSetErrorHandler, lib, "XSetErrorHandler")
		xSetErrorHandler(purego.NewCallback(
			func(_ uintptr, _ uintptr) int { return 0 }))

		var xOpenDisplay func(name *byte) uintptr
		purego.RegisterLibFunc(&xOpenDisplay, lib, "XOpenDisplay")
		if c.dpy = xOpenDisplay(nil); c.dpy == 0 {
			c.err = fmt.Errorf("%w: cannot open X display", ErrUnsupportedPlatform)
			return
		}
		c.screen = c.xDefaultScreen(c.dpy)
		c.root = c.xRootWindow(c.dpy, c.screen)
		c.atom = c.xInternAtom(c.dpy, cString("_NET_WM_PID"), 0)
		c.netWmName = c.xInternAtom(c.dpy, cString("_NET_WM_NAME"), 0)
		c.icon = c.xInternAtom(c.dpy, cString("_NET_WM_ICON"), 0)
		c.state = c.xInternAtom(c.dpy, cString("_NET_WM_STATE"), 0)
		c.stateMaxVert = c.xInternAtom(c.dpy, cString("_NET_WM_STATE_MAXIMIZED_VERT"), 0)
		c.stateMaxHorz = c.xInternAtom(c.dpy, cString("_NET_WM_STATE_MAXIMIZED_HORZ"), 0)
		c.stateFullscr = c.xInternAtom(c.dpy, cString("_NET_WM_STATE_FULLSCREEN"), 0)
	})
	return c.err
}

// findWindow ищет окно процесса (по _NET_WM_PID) в дереве окон.
//
// Из подходящих окон берётся самое большое по площади: служебные окна
// драйвера (меню, всплывающие подсказки) не должны попадать в результат.
// mainWindow возвращает окно главного окна приложения.
//
// Результат кэшируется: главное окно создаётся ПЕРВЫМ, поэтому первый
// поиск однозначен. Кэш сбрасывается, если окно исчезло (XID больше не
// отвечает).
func (c *x11Client) mainWindow() (uintptr, bool) {
	if c.win != 0 {
		if _, ok := c.windowGeometry(c.win); ok {
			return c.win, true
		}
		c.win = 0
	}
	win, ok := c.findWindow(c.root)
	if !ok {
		return 0, false
	}
	c.win = win
	return win, true
}

func (c *x11Client) findWindow(w uintptr) (uintptr, bool) {
	pid := uintptr(os.Getpid())
	var best uintptr
	var bestArea int
	var walk func(w uintptr, depth int)
	walk = func(w uintptr, depth int) {
		var root, parent uintptr
		var children *uintptr
		var n uint32
		if c.xQueryTree(c.dpy, w, &root, &parent, &children, &n) == 0 {
			return
		}
		var list []uintptr
		if children != nil && n > 0 {
			list = append(list, unsafe.Slice(children, n)...)
			c.xFree(unsafe.Pointer(children))
		}
		for _, child := range list {
			if c.windowPID(child) == pid {
				if r, ok := c.windowGeometry(child); ok {
					if area := r.Dx() * r.Dy(); area > bestArea {
						best, bestArea = child, area
					}
				}
			}
			// Глубже трёх уровней окна приложений не встречаются, а
			// обход всего дерева на каждом опросе стоил бы дорого.
			if depth < 3 {
				walk(child, depth+1)
			}
		}
	}
	walk(w, 0)
	return best, best != 0
}

// windowPID читает свойство _NET_WM_PID окна (0 - свойства нет).
func (c *x11Client) windowPID(w uintptr) uintptr {
	vals := c.cardinals(w, c.atom, 1)
	if len(vals) < 1 {
		return 0
	}
	return vals[0]
}

// WindowState описывает состояние окна, которое сообщает оконный
// менеджер (_NET_WM_STATE).
// WindowStateOf возвращает состояние окна терминала (Linux/X11).
//
// Нужно, чтобы приложение не «подгоняло» размер развёрнутого окна под
// целые клетки: такой запрос WM отвергает, а Fyne считает его
// выполненным - канва и настоящее окно расходятся, и незакрытая область
// остаётся белой (баг 0018).
func WindowStateOf() (WindowState, error) {
	if err := x11.connect(); err != nil {
		return WindowState{}, err
	}
	x11.mu.Lock()
	defer x11.mu.Unlock()

	win, ok := x11.mainWindow()
	if !ok {
		return WindowState{}, fmt.Errorf("%w: _NET_WM_PID=%d",
			ErrNoWindow, os.Getpid())
	}
	var st WindowState
	for _, atom := range x11.atoms(win, x11.state) {
		switch atom {
		case x11.stateMaxVert, x11.stateMaxHorz:
			st.Maximized = true
		case x11.stateFullscr:
			st.FullScreen = true
		}
	}
	return st, nil
}

// atoms читает свойство-список АТОМОВ окна (nil - свойства нет).
func (c *x11Client) atoms(w, property uintptr) []uintptr {
	if property == 0 {
		return nil
	}
	const xaAtom = 4 // предопределённый атом XA_ATOM
	var actType uintptr
	var actFmt int32
	var nitems, after uintptr
	var prop *byte
	status := c.xGetWindowProperty(c.dpy, w, property, 0, 64, 0, xaAtom,
		&actType, &actFmt, &nitems, &after, &prop)
	if status != 0 || prop == nil {
		return nil
	}
	defer c.xFree(unsafe.Pointer(prop))
	if actFmt != 32 || nitems < 1 {
		return nil
	}
	raw := unsafe.Slice((*uintptr)(unsafe.Pointer(prop)), nitems)
	out := make([]uintptr, nitems)
	copy(out, raw)
	return out
}

// cardinals читает до n значений свойства-списка CARDINAL (nil - нет
// свойства или оно другого формата).
func (c *x11Client) cardinals(w, atom uintptr, n int) []uintptr {
	if atom == 0 || n < 1 {
		return nil
	}
	var actType uintptr
	var actFmt int32
	var nitems, after uintptr
	var prop *byte
	status := c.xGetWindowProperty(c.dpy, w, atom, 0, int(n), 0,
		xaCardinal, &actType, &actFmt, &nitems, &after, &prop)
	if status != 0 || prop == nil {
		return nil
	}
	defer c.xFree(unsafe.Pointer(prop))
	if actFmt != 32 || nitems < 1 {
		return nil
	}
	raw := unsafe.Slice((*uintptr)(unsafe.Pointer(prop)), nitems)
	out := make([]uintptr, nitems)
	copy(out, raw)
	return out
}

// windowGeometry возвращает прямоугольник окна в координатах корневого
// окна (пиксели экрана).
func (c *x11Client) windowGeometry(w uintptr) (image.Rectangle, bool) {
	var root uintptr
	var x, y int32
	var width, height, border, depth uint32
	if c.xGetGeometry(c.dpy, w, &root, &x, &y, &width, &height,
		&border, &depth) == 0 {
		return image.Rectangle{}, false
	}
	var rootX, rootY int32
	var child uintptr
	if c.xTranslateCoordinates(c.dpy, w, c.root, 0, 0, &rootX, &rootY,
		&child) == 0 {
		return image.Rectangle{}, false
	}
	return image.Rect(int(rootX), int(rootY),
		int(rootX)+int(width), int(rootY)+int(height)), true
}

// WindowPosition возвращает позицию окна на экране (левый верхний угол
// клиентской области, пиксели экрана).
//
// Это те же координаты, в которых работает desktop.Window.RequestPosition:
// XMoveWindow запрашивает позицию клиентской области, и оконный менеджер
// ставит оформление вокруг неё (проверено на xfwm4). Сохранение и
// восстановление ровно одного и того же значения даёт стабильное
// положение окна при каждом запуске (SPEC C8).
func WindowPosition() (int, int, error) {
	if err := x11.connect(); err != nil {
		return 0, 0, err
	}
	x11.mu.Lock()
	defer x11.mu.Unlock()

	win, ok := x11.mainWindow()
	if !ok {
		return 0, 0, fmt.Errorf("%w: _NET_WM_PID=%d", ErrNoWindow, os.Getpid())
	}
	client, ok := x11.windowGeometry(win)
	if !ok {
		return 0, 0, fmt.Errorf("%w: cannot read window geometry",
			ErrUnsupportedPlatform)
	}
	return client.Min.X, client.Min.Y, nil
}

// WindowPositionOfOther возвращает позицию окна процесса, отличного от
// главного (окно настроек), в пикселях экрана.
//
// Fyne позицию окна не отдаёт, а XID окна настроек приложению неизвестен:
// поэтому берём самое большое окно процесса, кроме главного (SPEC U2/C8).
func WindowPositionOfOther() (int, int, error) {
	if err := x11.connect(); err != nil {
		return 0, 0, err
	}
	x11.mu.Lock()
	defer x11.mu.Unlock()

	main, ok := x11.mainWindow()
	if !ok {
		return 0, 0, fmt.Errorf("%w: _NET_WM_PID=%d", ErrNoWindow, os.Getpid())
	}
	other, ok := x11.findOtherWindow(main)
	if !ok {
		return 0, 0, fmt.Errorf("%w: no secondary window", ErrNoWindow)
	}
	client, ok := x11.windowGeometry(other)
	if !ok {
		return 0, 0, fmt.Errorf("%w: cannot read window geometry",
			ErrUnsupportedPlatform)
	}
	return client.Min.X, client.Min.Y, nil
}

// WindowPositionByTitle возвращает позицию вспомогательного окна процесса с
// заданным заголовком (_NET_WM_NAME/WM_NAME), в пикселях экрана.
//
// Нужно, когда у процесса НЕСКОЛЬКО вспомогательных окон (настройки и
// справка): WindowPositionOfOther берёт «самое большое», и позиция одного
// окна сохранялась в геометрию другого (баг 2026.11.20).
func WindowPositionByTitle(title string) (int, int, error) {
	if err := x11.connect(); err != nil {
		return 0, 0, err
	}
	x11.mu.Lock()
	defer x11.mu.Unlock()

	main, ok := x11.mainWindow()
	if !ok {
		return 0, 0, fmt.Errorf("%w: _NET_WM_PID=%d", ErrNoWindow, os.Getpid())
	}
	win, ok := x11.findWindowByTitle(main, title)
	if !ok {
		return 0, 0, fmt.Errorf("%w: title %q", ErrNoWindow, title)
	}
	client, ok := x11.windowGeometry(win)
	if !ok {
		return 0, 0, fmt.Errorf("%w: cannot read window geometry",
			ErrUnsupportedPlatform)
	}
	return client.Min.X, client.Min.Y, nil
}

// findWindowByTitle ищет вспомогательное окно процесса с заданным заголовком
// (сначала точное совпадение, затем - по вхождению без учёта регистра:
// Fyne может добавить префикс/суффикс).
func (c *x11Client) findWindowByTitle(main uintptr, title string) (uintptr, bool) {
	pid := uintptr(os.Getpid())
	want := strings.ToLower(strings.TrimSpace(title))
	var found, fuzzy uintptr
	var walk func(w uintptr, depth int)
	walk = func(w uintptr, depth int) {
		var root, parent uintptr
		var children *uintptr
		var n uint32
		if c.xQueryTree(c.dpy, w, &root, &parent, &children, &n) == 0 {
			return
		}
		var list []uintptr
		if children != nil && n > 0 {
			list = append(list, unsafe.Slice(children, n)...)
			c.xFree(unsafe.Pointer(children))
		}
		for _, child := range list {
			if child != main && c.windowPID(child) == pid {
				name := strings.ToLower(strings.TrimSpace(c.windowName(child)))
				if name == want && want != "" {
					found = child
				} else if fuzzy == 0 && want != "" && len(name) > 0 &&
					(strings.Contains(name, want) ||
						strings.Contains(want, name)) {
					fuzzy = child
				}
			}
			if depth < 3 {
				walk(child, depth+1)
			}
		}
	}
	walk(c.root, 0)
	if found != 0 {
		return found, true
	}
	return fuzzy, fuzzy != 0
}

// windowName читает заголовок окна: _NET_WM_NAME (UTF8_STRING), иначе
// WM_NAME (STRING, предопределённый атом 39).
func (c *x11Client) windowName(w uintptr) string {
	for _, prop := range []uintptr{c.netWmName, 39} {
		if prop == 0 {
			continue
		}
		if s := c.stringProp(w, prop); s != "" {
			return s
		}
	}
	return ""
}

// stringProp читает строковое свойство окна (формат 8).
func (c *x11Client) stringProp(w, property uintptr) string {
	var actType uintptr
	var actFmt int32
	var nitems, after uintptr
	var prop *byte
	status := c.xGetWindowProperty(c.dpy, w, property, 0, 1024, 0, 0,
		&actType, &actFmt, &nitems, &after, &prop)
	if status != 0 || prop == nil {
		return ""
	}
	defer c.xFree(unsafe.Pointer(prop))
	if actFmt != 8 || nitems == 0 {
		return ""
	}
	return string(unsafe.Slice(prop, nitems))
}

// findOtherWindow ищет самое большое окно процесса, кроме main.
func (c *x11Client) findOtherWindow(main uintptr) (uintptr, bool) {
	pid := uintptr(os.Getpid())
	var best uintptr
	var bestArea int
	var walk func(w uintptr, depth int)
	walk = func(w uintptr, depth int) {
		var root, parent uintptr
		var children *uintptr
		var n uint32
		if c.xQueryTree(c.dpy, w, &root, &parent, &children, &n) == 0 {
			return
		}
		var list []uintptr
		if children != nil && n > 0 {
			list = append(list, unsafe.Slice(children, n)...)
			c.xFree(unsafe.Pointer(children))
		}
		for _, child := range list {
			if child != main && c.windowPID(child) == pid {
				if r, ok := c.windowGeometry(child); ok {
					if area := r.Dx() * r.Dy(); area > bestArea {
						best, bestArea = child, area
					}
				}
			}
			if depth < 3 {
				walk(child, depth+1)
			}
		}
	}
	walk(c.root, 0)
	return best, best != 0
}

// cString возвращает C-строку из Go-строки (вызывающий не должен
// удерживать результат дольше вызова).
func cString(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

// EOF: "x11_linux.go"
