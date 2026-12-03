// File: "startup_x11.go"

//go:build gui && linux && cgo && !wayland

package main

/*
#cgo LDFLAGS: -lX11
#include <X11/Xlib.h>
#include <string.h>

// cterm_x11_open открывает отдельное подключение к X11 (NULL - дисплея
// нет). Своё подключение, а не внутренний ресурс GLFW/Fyne: паники в
// обёртке glfw.GetX11Display при накопленной ошибке GLFW не будет, а
// сообщений за запуск всего одно-три.
static void *cterm_x11_open(void) {
    return (void *)XOpenDisplay(NULL);
}

static void cterm_x11_close(void *display) {
    if (display != NULL) {
        XCloseDisplay((Display *)display);
    }
}

// cterm_startup_chunk отправляет одну порцию сообщения startup notification
// (libsn) в корневое окно: первая - _NET_STARTUP_INFO_BEGIN, остальные -
// _NET_STARTUP_INFO. Маска события - как в libsn (sn_internal_broadcast_
// xmessage): SubstructureNotifyMask|SubstructureRedirectMask.
static void cterm_startup_chunk(void *display, int begin,
                                const unsigned char *data, int len) {
    Display *dpy = (Display *)display;
    XEvent ev;

    if (dpy == NULL || len < 0 || len > (int)sizeof ev.xclient.data.b) {
        return;
    }
    memset(&ev, 0, sizeof ev);
    ev.xclient.type = ClientMessage;
    ev.xclient.window = DefaultRootWindow(dpy);
    ev.xclient.message_type = XInternAtom(dpy,
        begin ? "_NET_STARTUP_INFO_BEGIN" : "_NET_STARTUP_INFO", False);
    ev.xclient.format = 8;
    memcpy(ev.xclient.data.b, data, (size_t)len);
    XSendEvent(dpy, ev.xclient.window, False,
               SubstructureNotifyMask | SubstructureRedirectMask, &ev);
    XFlush(dpy);
}
*/
import "C"

import (
	"unsafe"

	"github.com/go-gl/glfw/v3.4/glfw"
)

// sendStartupInfo отправляет порции сообщения startup notification в
// корневое окно X11. Подключение открывается на одно сообщение (см.
// cterm_x11_open): за запуск порций одна-три, накладные расходы
// незаметны, а зависимость от внутренних ресурсов GLFW/Fyne не нужна.
func sendStartupInfo(chunks []startupChunk) {
	display := C.cterm_x11_open()
	if display == nil {
		return
	}
	defer C.cterm_x11_close(display)
	for _, chunk := range chunks {
		begin := 0
		if chunk.first {
			begin = 1
		}
		C.cterm_startup_chunk(display, C.int(begin),
			(*C.uchar)(unsafe.Pointer(&chunk.data[0])),
			C.int(len(chunk.data)))
	}
}

// setX11WindowClass задаёт ICCCM WM_CLASS (instance и class) для
// следующего окна GLFW. Без этого GLFW берёт class из заголовка окна
// ("cterm - user@host: ~"), а StartupWMClass=cterm в .desktop не
// совпадает: WM не связывает окно с пунктом меню и неустойчиво группирует
// окна в панели задач (баг 0012). Пустое имя (window.name без значения)
// оставляет поведение GLFW по умолчанию.
func setX11WindowClass(name string) {
	if name == "" {
		return
	}
	glfw.WindowHintString(glfw.X11InstanceName, name)
	glfw.WindowHintString(glfw.X11ClassName, name)
}

// EOF: "startup_x11.go"
