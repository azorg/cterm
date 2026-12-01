// File: "main.go"

//go:build gui

/*
osk-shot — рендер одного состояния экранной клавиатуры (fyneosk) в окно для
снятия скриншота. Используется скриптом pkg/fyneosk/screenshots/make.sh:
скрипт поднимает Xvfb, запускает этот бинарник с нужными переменными и
сохраняет PNG.

Переменные окружения:

	OSKSHOT_LANG=ru|en                       язык (по умолчанию en)
	OSKSHOT_PAGE=letters|symbols|fn          слой (letters)
	OSKSHOT_MODE=portrait-full|portrait-compact|landscape-full|landscape-compact
	OSKSHOT_SHIFT=off|once|lock              состояние Shift
	OSKSHOT_CTRL=off|once|lock               состояние Ctrl (для демонстрации)
	OSKSHOT_COLLAPSED=1                      свёрнутый вид (один ряд)

Окно всегда 1200x420, клавиатура прижата к НИЗУ: скриншоты получаются
одного размера, клавиатура сравнивается построчно.
*/
package main

import (
	"os"

	"github.com/azorg/cterm/pkg/fyneosk"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	a := app.New()
	w := a.NewWindow("osk-shot")
	w.Resize(fyne.NewSize(1200, 420))

	p := fyneosk.New(fyneosk.Sink{})
	// РАСКЛАДКИ ИЗ ДАННЫХ — так же, как в приложении (cterm): иначе
	// скриншоты не соответствуют реальному --osk (баг 2026.11.22).
	if all, err := fyneosk.LoadLayouts(); err == nil {
		chosen, _ := fyneosk.SelectLayouts("", all)
		p.SetLayouts(chosen)
	}
	p.SetLanguage(fyneosk.Russian)
	if env("OSKSHOT_LANG", "en") != "ru" {
		p.SetLanguage(fyneosk.English)
	}
	switch env("OSKSHOT_MODE", "portrait-full") {
	case "portrait-compact":
		p.SetMode(fyneosk.ModePortraitCompact)
	case "landscape-full":
		p.SetMode(fyneosk.ModeLandscapeFull)
	case "landscape-compact":
		p.SetMode(fyneosk.ModeLandscapeCompact)
	default:
		p.SetMode(fyneosk.ModePortraitFull)
	}
	if env("OSKSHOT_COLLAPSED", "") == "1" {
		p.SetCollapsed(true)
	}
	mod := func(v string) fyneosk.ModifierState {
		switch v {
		case "once":
			return fyneosk.ModOneShot
		case "lock":
			return fyneosk.ModLock
		}
		return fyneosk.ModOff
	}
	p.SetModifiers(mod(env("OSKSHOT_SHIFT", "off")),
		mod(env("OSKSHOT_CTRL", "off")), fyneosk.ModOff, fyneosk.ModOff)
	// ВАЖНО: для слоя БУКВЫ SetLayer не вызываем — LayerEN/LayerRU в нём
	// означают ЯЗЫК и сбросили бы выбранный SetLanguage (баг скриншотов).
	switch env("OSKSHOT_PAGE", "letters") {
	case "symbols":
		p.SetLayer(fyneosk.LayerSymbols)
	case "fn":
		p.SetLayer(fyneosk.LayerFn)
	}

	// Клавиатура прижата к низу окна: остальное — фон темы.
	w.SetContent(container.NewBorder(nil, p, nil, nil, layout.NewSpacer()))
	w.ShowAndRun()
}

// EOF: "main.go"
