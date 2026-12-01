// File: "link.go"

//go:build gui

package main

// Открытие гиперссылок OSC 8 (SPEC T15, S4): Ctrl+клик по клетке со
// ссылкой. Открываются ТОЛЬКО схемы из allowlist (http/https/file);
// остальные отвергаются с записью NOTICE - программа не должна запускать
// произвольные обработчики по команде из вывода (mailto:, data:,
// javascript: и т.п.). Перед открытием показывается подтверждение с
// адресом: текстом ссылки управляет программа, пользователь должен
// видеть, куда идёт переход.
//
// Диалог строится общим конструктором (dialog.go): fyne.io/.../dialog не
// используется - он тянет зависимость fancyfs.

import (
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/widget"

	"github.com/azorg/xlog"
)

// maxLinkLen - предел длины адреса для показа в диалоге и журнале.
const maxLinkLen = 300

// allowedLinkScheme сообщает, разрешена ли схема гиперссылки
// (SPEC S4: http/https/file, регистр не важен).
func allowedLinkScheme(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "file":
		return true
	}
	return false
}

// shortLink обрезает адрес для показа (диалог/журнал).
func shortLink(link string) string {
	if len(link) <= maxLinkLen {
		return link
	}
	return link[:maxLinkLen] + "..."
}

// linkClicker возвращает обработчик Ctrl+клика для виджета w: находит
// ссылку в клетке, проверяет схему и после подтверждения открывает её.
func linkClicker(linkAt func(x, y int) string, win fyne.Window,
	log *xlog.Logger) func(x, y int) bool {
	return func(x, y int) bool {
		if linkAt == nil {
			return false
		}
		link := linkAt(x, y)
		if link == "" {
			return false
		}
		if !allowedLinkScheme(link) {
			if log != nil {
				log.Notice("hyperlink rejected: scheme not allowed",
					"url", shortLink(link))
			}
			return true
		}
		showLinkConfirm(win, link, log)
		return true
	}
}

// openLink открывает адрес через стандартный механизм ОС.
func openLink(link string, log *xlog.Logger) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil {
		if log != nil {
			log.Error("open hyperlink: bad url", "err", err)
		}
		return
	}
	if err := fyne.CurrentApp().OpenURL(u); err != nil && log != nil {
		log.Error("open hyperlink fail", "err", err, "url", shortLink(link))
	}
}

// showLinkConfirm показывает подтверждение перехода по ссылке.
func showLinkConfirm(win fyne.Window, link string, log *xlog.Logger) {
	if win == nil {
		openLink(link, log) // нет окна (тест/консоль) - открываем сразу
		return
	}

	var d *appDialog
	openBtn := widget.NewButton(lang.L("Open"), func() {
		if d != nil {
			d.Hide()
		}
		openLink(link, log)
	})
	openBtn.Importance = widget.HighImportance
	cancelBtn := widget.NewButton(lang.L("Cancel"), func() {
		if d != nil {
			d.Hide()
		}
	})
	cancelBtn.Importance = widget.LowImportance

	body := widget.NewLabel(shortLink(link))
	body.Wrapping = fyne.TextWrapWord
	d = showAppDialog(win, dialogOpts{
		Title:   lang.L("Open link?"),
		Buttons: []fyne.CanvasObject{cancelBtn, openBtn},
		Width:   520,
	}, body)
}
