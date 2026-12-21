// File: "oskstate.go"

//go:build gui

/*
Файл состояния экранной клавиатуры cterm.

Сам виджет (pkg/fyneosk) не знает про каталоги приложения: он отдаёт и
принимает fyneosk.State, а путь и формат файла - дело приложения. Здесь
состояние лежит отдельно от window.yaml (чтобы не менять формат
состояния окна) в ~/.local/state/cterm/osk.json.

Совместимость: старый формат писал {"ru":true,"collapsed":true}; новый
пишет ещё и "language":"ru|en". Читаются оба.
*/
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/azorg/cterm"
	"github.com/azorg/cterm/pkg/atomicwrite"
	"github.com/azorg/cterm/pkg/fyneosk"
)

// oskStateFile - формат файла состояния OSK.
type oskStateFile struct {
	// RU - старый формат (до выделения pkg/fyneosk).
	RU bool `json:"ru,omitempty"`
	// Language - "ru" | "en" (пусто - см. RU).
	Language  string `json:"language,omitempty"`
	Collapsed bool   `json:"collapsed,omitempty"`
	// Compact - компактная клавиатура (5 рядов); false - расширенная.
	Compact bool `json:"compact,omitempty"`
	// KeyScale - высота клавиш (доля ширины, 0.33..3.0; 0 - авто).
	KeyScale float32 `json:"key-scale,omitempty"`
	// ScaleWidth - ширина панели, при которой выбран KeyScale. Без неё
	// при старте в окне другой ширины (fullscreen/windowed) высота клавиш
	// в пикселях не восстанавливалась (баги 0177/0183).
	ScaleWidth float32 `json:"scale-width,omitempty"`
	// Visible - клавиатура была ПОКАЗАНА при выходе. Сохраняется всегда
	// (и в мобильном, и в обычном режиме): при следующем старте
	// восстанавливается, если --osk не задан явно (баг 0140).
	Visible bool `json:"visible,omitempty"`
	// VisibleSet - поле Visible записано (нужно, чтобы отличить «скрыта»
	// от «старый файл без поля»).
	VisibleSet bool `json:"visible-set,omitempty"`
}

// oskStatePath возвращает путь к файлу состояния OSK. Источник истины -
// cterm.OSKStatePath (XDG/Windows/macOS), чтобы --reset удалял ровно тот
// файл, который пишет приложение.
func oskStatePath() string { return cterm.OSKStatePath() }

// loadOSKState восстанавливает раскладку и свёрнутость (мягко: ошибки
// чтения игнорируются - клавиатура просто начнёт с умолчаний).
// Второй результат - файл состояния был прочитан.
func loadOSKState(p *fyneosk.Panel) bool {
	if p == nil {
		return false
	}
	path := oskStatePath()
	if path == "" {
		return false
	}
	data, err := cterm.ReadRegularLimited(path, 256<<10)
	if err != nil {
		return false
	}
	var st oskStateFile
	if json.Unmarshal(data, &st) != nil {
		return false
	}
	lang := fyneosk.English
	if st.Language == "ru" || (st.Language == "" && st.RU) {
		lang = fyneosk.Russian
	}
	p.SetState(fyneosk.State{Language: lang, Collapsed: st.Collapsed,
		Compact: st.Compact, KeyScale: st.KeyScale})
	if st.ScaleWidth > 1 {
		p.SetScaleWidth(st.ScaleWidth)
	}
	return true
}

// oskLanguageFromLocale выбирает раскладку по локали окружения: ru_* -
// русская, иначе английская. Нужна при ПЕРВОМ запуске (файла состояния
// ещё нет), иначе на русской прошивке клавиатура открывалась английской.
func oskLanguageFromLocale() fyneosk.Language {
	loc := strings.ToLower(envLocale())
	if strings.HasPrefix(loc, "ru") {
		return fyneosk.Russian
	}
	return fyneosk.English
}

// readOSKFile читает файл состояния OSK (мягко: ошибки - пустое состояние).
func readOSKFile() (oskStateFile, bool) {
	path := oskStatePath()
	if path == "" {
		return oskStateFile{}, false
	}
	data, err := cterm.ReadRegularLimited(path, 256<<10)
	if err != nil {
		return oskStateFile{}, false
	}
	var st oskStateFile
	if json.Unmarshal(data, &st) != nil {
		return oskStateFile{}, false
	}
	return st, true
}

// savedOSKVisible возвращает сохранённую видимость клавиатуры и признак
// «в файле она была» (старые файлы поля не имеют).
func savedOSKVisible() (bool, bool) {
	st, ok := readOSKFile()
	if !ok || !st.VisibleSet {
		return false, false
	}
	return st.Visible, true
}

// wantOSKAtStart решает, показывать ли клавиатуру при старте (баг 0140):
// явный --osk/CTERM_OSK принудительно показывает; иначе восстанавливается
// сохранённая видимость; если её нет (первый запуск) — в мобильном режиме
// показываем (планшет), на десктопе нет.
func wantOSKAtStart(forced, mobile, savedVisible, haveSaved bool) bool {
	if forced {
		return true
	}
	if haveSaved {
		return savedVisible
	}
	return mobile
}

// saveOSKState запоминает раскладку, свёрнутость, размер клавиш и
// ВИДИМОСТЬ клавиатуры (атомарно: файл не должен остаться обрезанным при
// выходе). Панель может быть ещё не создана (клавиатуру не открывали) —
// тогда сохраняются прежние настройки из файла и новая видимость.
func saveOSKState(p *fyneosk.Panel, visible bool) {
	path := oskStatePath()
	if path == "" {
		return
	}
	if p == nil {
		// Панели нет: не теряем сохранённые язык/размер, правим видимость.
		old, ok := readOSKFile()
		if !ok {
			old = oskStateFile{}
		}
		old.Visible, old.VisibleSet = visible, true
		writeOSKFile(path, old)
		return
	}
	st := p.State()
	file := oskStateFile{Collapsed: st.Collapsed, Compact: st.Compact,
		KeyScale: st.KeyScale, ScaleWidth: p.ScaleWidth(),
		Visible: visible, VisibleSet: true}
	if st.Language == fyneosk.Russian {
		file.Language = "ru"
		file.RU = true // старым сборкам cterm
	} else {
		file.Language = "en"
	}
	writeOSKFile(path, file)
}

// writeOSKFile записывает состояние OSK атомарно.
func writeOSKFile(path string, file oskStateFile) {
	data, err := json.Marshal(file)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	_ = atomicwrite.AtomicWrite(path, data, 0o600)
}

// EOF: "oskstate.go"
