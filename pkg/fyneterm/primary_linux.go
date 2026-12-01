// File: "primary_linux.go"

//go:build linux

package fyneterm

import (
	"os/exec"
	"strings"
	"time"

	"github.com/azorg/xlog"
)

// primaryTool - утилиты для работы с PRIMARY, когда нет X11 (Wayland) или
// свой слой недоступен.
//
// Fyne (через GLFW) умеет только CLIPBOARD: PRIMARY - это отдельный
// буфер X11 (вставка средней кнопкой), и его API в Fyne нет. На Linux/X11
// PRIMARY реализован СВОИМ слоем (primary_x11_linux.go, SPEC L3):
// XSetSelectionOwner + событийный цикл, без запуска xclip/xsel. Утилиты
// остаются запасным путём для Wayland (там нужен data-device протокол
// композитора) и для окружений без libX11.
var primaryTools = []struct {
	name string
	args []string
}{
	{"xclip", []string{"-selection", "primary", "-in"}},
	{"wl-copy", []string{"--primary"}},
	{"xsel", []string{"--primary", "--input"}},
}

// setPrimary копирует текст в PRIMARY (вставка средней кнопкой).
//
// Если ни одной утилиты нет, операция игнорируется: штатное копирование
// в CLIPBOARD работает всегда. Диагностика - через пакетный обработчик
// (см. SetPrimaryLogger).
// primaryLog - журнал для сообщений о PRIMARY (nil - молчать).
var primaryLog *xlog.Logger

// SetPrimaryLogger задаёт журнал для сообщений о X11 PRIMARY.
func SetPrimaryLogger(log *xlog.Logger) { primaryLog = log }

// setPrimary копирует текст в PRIMARY (вставка средней кнопкой).
func setPrimary(text string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	// Свой X11-слой: без процессов и без внешних пакетов (SPEC L3).
	if primaryX11Set(text) {
		return
	}
	for _, tool := range primaryTools {
		path, err := exec.LookPath(tool.name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, tool.args...)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			return
		}
	}
	if primaryLog != nil {
		primaryLog.Debug("primary: no X11 owner and no usable tool")
	}
}

// getPrimary читает PRIMARY (для вставки средней кнопкой).
//
// Сначала свой X11-слой (XConvertSelection с таймаутом), затем внешние
// утилиты: на Wayland и в окружениях без libX11 иначе не прочитать.
func getPrimary() string {
	if text, ok := primaryX11Get(); ok {
		return text
	}
	tools := []struct {
		name string
		args []string
	}{
		{"xclip", []string{"-selection", "primary", "-o"}},
		{"wl-paste", []string{"--primary", "--no-newline"}},
		{"xsel", []string{"--primary", "--output"}},
	}
	for _, tool := range tools {
		path, err := exec.LookPath(tool.name)
		if err != nil {
			continue
		}
		out, err := exec.Command(path, tool.args...).Output()
		if err == nil {
			return string(out)
		}
	}
	return ""
}

// primaryTimeout - сколько ждать ответа владельца PRIMARY при чтении.
//
// Владелец может не отвечать (зависший клиент) - вставка средней кнопкой
// не должна блокировать интерфейс дольше этого срока.
const primaryTimeout = 300 * time.Millisecond

// primaryX11Set делает текст содержимым PRIMARY своим X11-слоем.
func primaryX11Set(text string) bool {
	if !primaryOwner.setPrimary(text) {
		if primaryLog != nil {
			primaryLog.Debug("primary: X11 owner unavailable")
		}
		return false
	}
	return true
}

// primaryX11Get читает PRIMARY своим X11-слоем.
func primaryX11Get() (string, bool) {
	return primaryReader.getPrimary(primaryTimeout)
}

// EOF: "primary_linux.go"
