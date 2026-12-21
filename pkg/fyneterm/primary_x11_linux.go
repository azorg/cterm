// File: "primary_x11_linux.go"

//go:build linux

package fyneterm

import (
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Свой слой X11 PRIMARY (SPEC L3): владение выделением и его чтение без
// внешних утилит (xclip/xsel/wl-copy).
//
// Зачем: Fyne (через GLFW) умеет только CLIPBOARD, а PRIMARY - отдельный
// буфер X11 (вставка средней кнопкой). Раньше мы запускали xclip на каждое
// копирование и на каждую вставку: это процессы, зависимость от пакета в
// системе и задержка. Здесь то же самое делается запросом к X-серверу.
//
// Соединение СВОЁ (не общее с x11Client из x11_linux.go): владелец
// выделения обязан держать событийный цикл (SelectionRequest приходят
// асинхронно), и блокировать общий опрос геометрии окна нельзя.

// Коды событий X11.
const (
	xSelectionClear     = 29
	xSelectionRequest   = 30
	xSelectionNotify    = 31
	xPropertyChangeMask = 1 << 22
)

// propertyNone - None для X11 (нет свойства/атома).
const propertyNone = 0

// primaryX11 держит соединение и состояние владельца PRIMARY.
type primaryX11 struct {
	once sync.Once
	err  error

	// mu защищает text и dpy: событийный цикл отвечает на запросы и
	// читает текст под этим мьютексом.
	mu  sync.Mutex
	dpy uintptr
	// win - скрытое окно-владелец выделения.
	win uintptr

	// loopOnce запускает событийный цикл ровно один раз: два цикла на
	// одном соединении Xlib конкурировали бы за XNextEvent.
	loopOnce sync.Once

	// text - текущее содержимое PRIMARY (что отдаём по запросу).
	text string
	// owns - мы сейчас владеем выделением.
	owns bool

	// Журнал диагностики (nil - молчать).
	log func(format string, args ...any)

	sAtomPrimary uintptr
	sAtomUTF8    uintptr
	sAtomString  uintptr
	sAtomText    uintptr
	sAtomTargets uintptr

	xCloseDisplay       func(dpy uintptr) int32
	xDefaultRootWindow  func(dpy uintptr) uintptr
	xCreateSimpleWindow func(dpy uintptr, parent uintptr, x, y int32,
		w, h, border int32, borderPix, bg uintptr) uintptr
	xInternAtom        func(dpy uintptr, name *byte, only int32) uintptr
	xSetSelectionOwner func(dpy uintptr, sel, owner, t uintptr) int32
	xGetSelectionOwner func(dpy uintptr, sel uintptr) uintptr
	xNextEvent         func(dpy uintptr, ev *byte) int32
	xSendEvent         func(dpy uintptr, w uintptr, propagate int32,
		mask int, ev *byte) int32
	xChangeProperty func(dpy uintptr, w, prop, typ uintptr, format int32,
		mode int32, data *byte, n int32) int32
	xGetWindowProperty func(dpy uintptr, w, prop uintptr, off, length int,
		del int32, reqType uintptr, actType *uintptr, actFmt *int32,
		n, after *uintptr, data **byte) int32
	xConvertSelection func(dpy uintptr, sel, target, prop, requestor, t uintptr) int32
	xPending          func(dpy uintptr) int32
	xFlush            func(dpy uintptr) int32
	xSync             func(dpy uintptr, discard int32) int32
	xFree             func(ptr unsafe.Pointer) int32
	xDestroyWindow    func(dpy uintptr, w uintptr) int32
}

// primaryOwner - соединение-владелец PRIMARY (обслуживает SelectionRequest
// своим событийным циклом).
//
// Чтение идёт через ОТДЕЛЬНОЕ соединение (primaryReader): событийный цикл
// владельца читает очередь событий своего соединения, и SelectionNotify
// для запроса чтения достался бы ему, а не читателю.
var primaryOwner primaryX11

// primaryReader - отдельное соединение для чтения PRIMARY.
var primaryReader primaryX11

// xEventBuffer - буфер под XEvent: 24 машинных слова (192 байта на
// 64-битных, 96 на 32-битных). Слово-индексы одинаковы для обеих
// архитектур: type/word0, serial/word1, send_event/word2, display/word3,
// union начинается с word4.
type xEventBuffer [24]uintptr

// typeOf читает поле type (int) из события.
func (e *xEventBuffer) typeOf() int32 { return *(*int32)(unsafe.Pointer(&e[0])) }

// word читает поле-слово (Window/Atom/Time/Display) по индексу слова.
func (e *xEventBuffer) word(i int) uintptr { return e[i] }

// setWord записывает поле-слово по индексу слова.
func (e *xEventBuffer) setWord(i int, v uintptr) { e[i] = v }

// setIntWord записывает int32 в слово по индексу.
func (e *xEventBuffer) setIntWord(i int, v int32) {
	*(*int32)(unsafe.Pointer(&e[i])) = v
}

// connect открывает соединение и создаёт скрытое окно-владельца.
func (p *primaryX11) connect() error {
	p.once.Do(func() {
		var lib uintptr
		for _, name := range []string{"libX11.so.6", "libX11.so"} {
			l, err := purego.Dlopen(name, purego.RTLD_NOW)
			if err == nil {
				lib = l
				break
			}
		}
		if lib == 0 {
			p.err = ErrUnsupportedPlatform
			return
		}
		if err := ensureXThreads(); err != nil {
			p.err = err
			return
		}
		purego.RegisterLibFunc(&p.xCloseDisplay, lib, "XCloseDisplay")
		purego.RegisterLibFunc(&p.xDefaultRootWindow, lib, "XDefaultRootWindow")
		purego.RegisterLibFunc(&p.xCreateSimpleWindow, lib, "XCreateSimpleWindow")
		purego.RegisterLibFunc(&p.xInternAtom, lib, "XInternAtom")
		purego.RegisterLibFunc(&p.xSetSelectionOwner, lib, "XSetSelectionOwner")
		purego.RegisterLibFunc(&p.xGetSelectionOwner, lib, "XGetSelectionOwner")
		purego.RegisterLibFunc(&p.xNextEvent, lib, "XNextEvent")
		purego.RegisterLibFunc(&p.xSendEvent, lib, "XSendEvent")
		purego.RegisterLibFunc(&p.xChangeProperty, lib, "XChangeProperty")
		purego.RegisterLibFunc(&p.xGetWindowProperty, lib, "XGetWindowProperty")
		purego.RegisterLibFunc(&p.xConvertSelection, lib, "XConvertSelection")
		purego.RegisterLibFunc(&p.xPending, lib, "XPending")
		purego.RegisterLibFunc(&p.xFlush, lib, "XFlush")
		purego.RegisterLibFunc(&p.xSync, lib, "XSync")
		purego.RegisterLibFunc(&p.xFree, lib, "XFree")
		purego.RegisterLibFunc(&p.xDestroyWindow, lib, "XDestroyWindow")

		var openDisplay func(name *byte) uintptr
		purego.RegisterLibFunc(&openDisplay, lib, "XOpenDisplay")
		if p.dpy = openDisplay(nil); p.dpy == 0 {
			p.err = ErrUnsupportedPlatform
			return
		}
		p.sAtomPrimary = p.intern("PRIMARY")
		p.sAtomUTF8 = p.intern("UTF8_STRING")
		p.sAtomString = p.intern("STRING")
		p.sAtomText = p.intern("TEXT")
		p.sAtomTargets = p.intern("TARGETS")
		root := p.xDefaultRootWindow(p.dpy)
		// Скрытое окно 1x1: владельцу выделения окно нужно только как
		// адрес для SelectionRequest/SelectionClear.
		p.win = p.xCreateSimpleWindow(p.dpy, root, 0, 0, 1, 1, 0, 0, 0)
		if p.win == 0 {
			// Не теряем Display* при отказе создания окна (аудит AUD-2-50).
			p.xCloseDisplay(p.dpy)
			p.dpy = 0
			p.err = ErrUnsupportedPlatform
		}
	})
	return p.err
}

// intern возвращает атом по имени (создавая его при необходимости).
func (p *primaryX11) intern(name string) uintptr {
	b := append([]byte(name), 0)
	return p.xInternAtom(p.dpy, &b[0], 0)
}

// setPrimary делает текст содержимым PRIMARY и, если нужно, запускает
// событийный цикл, который отвечает на запросы других клиентов.
func (p *primaryX11) setPrimary(text string) bool {
	if err := p.connect(); err != nil {
		return false
	}
	p.mu.Lock()
	p.text = text
	p.xSetSelectionOwner(p.dpy, p.sAtomPrimary, p.win, 0 /* CurrentTime */)
	p.xSync(p.dpy, 0)
	owns := p.xGetSelectionOwner(p.dpy, p.sAtomPrimary) == p.win
	p.owns = owns
	p.mu.Unlock()

	if owns {
		p.loopOnce.Do(func() { go p.loop() })
	}
	return owns
}

// loop обслуживает запросы выделения: пока мы владеем PRIMARY, другие
// клиенты просят у нас данные (SelectionRequest) и мы отвечаем.
//
// Цикл живёт до конца процесса (или до потери владения): поток ОС
// освобождается в XNextEvent, а при выходе из приложения соединение
// закрывает ядро. Перезапуск не нужен - текст заменяется под мьютексом.
func (p *primaryX11) loop() {
	var ev xEventBuffer
	for {
		p.mu.Lock()
		if p.dpy == 0 {
			p.mu.Unlock()
			return
		}
		if p.xPending(p.dpy) <= 0 {
			p.mu.Unlock()
			time.Sleep(5 * time.Millisecond)
			continue
		}
		if p.xNextEvent(p.dpy, (*byte)(unsafe.Pointer(&ev[0]))) != 0 {
			p.mu.Unlock()
			return
		}
		switch ev.typeOf() {
		case xSelectionRequest:
			p.handleRequestLocked(&ev)
		case xSelectionClear:
			// Выделение забрал другой клиент - отдаём без борьбы.
			if ev.word(5) == p.sAtomPrimary {
				p.owns = false
			}
		}
		p.mu.Unlock()
	}
}

// handleRequestLocked отвечает на запрос данных выделения; p.mu
// удерживается вызывающим (аудит AUD-2-06: все вызовы Xlib на p.dpy под
// одним мьютексом).
func (p *primaryX11) handleRequestLocked(ev *xEventBuffer) {
	requestor := ev.word(5)
	selection := ev.word(6)
	target := ev.word(7)
	property := ev.word(8)
	if selection != p.sAtomPrimary {
		return
	}
	if property == propertyNone {
		property = target
	}
	text := p.text

	var data []byte
	var typ uintptr
	ok := true
	switch target {
	case p.sAtomTargets:
		typ = 4 // XA_ATOM
		atoms := []uintptr{p.sAtomUTF8, p.sAtomString, p.sAtomText}
		wsize := int(unsafe.Sizeof(uintptr(0)))
		data = make([]byte, len(atoms)*wsize)
		for i, a := range atoms {
			xw := a
			if wsize == 4 {
				*(*uint32)(unsafe.Pointer(&data[i*wsize])) = uint32(xw)
			} else {
				*(*uintptr)(unsafe.Pointer(&data[i*wsize])) = xw
			}
		}
	case p.sAtomUTF8, p.sAtomText:
		typ = p.sAtomUTF8
		data = []byte(text)
	case p.sAtomString:
		typ = p.sAtomString
		data = []byte(text)
	default:
		ok = false
	}
	if ok {
		var ptr *byte
		if len(data) > 0 {
			ptr = &data[0]
		}
		p.xChangeProperty(p.dpy, requestor, property, typ, 8, 0,
			ptr, int32(len(data)))
	}
	p.sendNotify(requestor, selection, target, property, ok)
	p.xFlush(p.dpy)
}

// sendNotify отправляет SelectionNotify запросившему клиенту.
//
// Раскладка XSelectionEvent: type 0, serial 8, send_event 16, display 24,
// requestor 32, selection 40, target 48, property 56, time 64.
func (p *primaryX11) sendNotify(requestor, selection, target, property uintptr,
	ok bool) {

	var ev xEventBuffer
	*(*int32)(unsafe.Pointer(&ev[0])) = xSelectionNotify
	*(*int32)(unsafe.Pointer(&ev[2])) = 1 // send_event
	ev.setWord(4, requestor)
	ev.setWord(5, selection)
	ev.setWord(6, target)
	if ok {
		ev.setWord(7, property)
	} else {
		ev.setWord(7, propertyNone) // отказ: property = None
	}
	p.xSendEvent(p.dpy, requestor, 0, 0,
		(*byte)(unsafe.Pointer(&ev[0])))
}

// getPrimary читает PRIMARY у текущего владельца (своего или чужого).
//
// Своё соединение и своё окно-запросчик: XConvertSelection + ожидание
// SelectionNotify с ограничением по времени (без него вставка средней
// кнопкой могла зависнуть, если владелец не отвечает).
func (p *primaryX11) getPrimary(timeout time.Duration) (string, bool) {
	if err := p.connect(); err != nil {
		return "", false
	}
	// Всё соединение читателя и его Xlib-вызовы под одним мьютексом
	// (аудит AUD-2-06: раньше getPrimary работал без блокировки).
	p.mu.Lock()
	defer p.mu.Unlock()
	prop := p.intern("CTERM_PRIMARY")

	p.xConvertSelection(p.dpy, p.sAtomPrimary, p.sAtomUTF8, prop, p.win, 0)
	p.xFlush(p.dpy)

	var ev xEventBuffer
	deadline := time.Now().Add(timeout)
	for {
		if p.xPending(p.dpy) > 0 {
			p.xNextEvent(p.dpy, (*byte)(unsafe.Pointer(&ev[0])))
			// XSelectionEvent: requestor 32, selection 40, target 48,
			// property 56, time 64.
			if ev.typeOf() == xSelectionNotify &&
				ev.word(5) == p.sAtomPrimary {
				if ev.word(7) == propertyNone {
					return "", false // владелец отказал
				}
				return p.readProperty(ev.word(7))
			}
			continue
		}
		if time.Now().After(deadline) {
			return "", false
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// readProperty читает строку из свойства окна (XGetWindowProperty).
//
// Раскладка на 64-битных: формат 8 - байты; для UTF8_STRING/STRING
// возвращаем как есть.
func (p *primaryX11) readProperty(prop uintptr) (string, bool) {
	var actType uintptr
	var actFmt int32
	var n, after uintptr
	var data *byte
	if p.xGetWindowProperty(p.dpy, p.win, prop, 0, 1<<20, 1, /* delete */
		propertyNone, &actType, &actFmt, &n, &after, &data) != 0 ||
		data == nil {
		return "", false
	}
	defer p.xFree(unsafe.Pointer(data))
	if n == 0 || actFmt != 8 {
		return "", false
	}
	raw := unsafe.Slice(data, int(n))
	return string(raw), true
}

// EOF: "primary_x11_linux.go"
