// File: "filepick.go"

//go:build gui

/*
Диалог выбора файла подложки (SPEC U2/W7, баг 0056).

Пакет fyne.io/fyne/v2/dialog не используется по той же причине, что и у
showColorPicker/showThemePath: он тянет зависимость fancyfs (диалоги
файлов). Поэтому диалог свой: список каталога, переход вверх и поле пути.

Список показывает сначала подкаталоги, затем файлы нужных расширений
(cterm.WallpaperExtensions: подложка - PNG/JPEG/GIF). Скрытые имена
(начинающиеся с точки) не показываются: в ~/.config и ~/.local их
десятки, а обоев там нет.

Поле пути - единственное состояние выбора: щелчок по каталогу переходит в
него, щелчок по файлу подставляет путь, «OK» принимает и набранный руками
путь. «OK» с каталогом - переход в каталог, с несуществующим путём -
сообщение в диалоге (fail-closed: применять нечего).
*/
package main

import (
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/azorg/cterm"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// pickerEntry - строка списка диалога выбора файла.
type pickerEntry struct {
	// name - имя внутри каталога (без пути).
	name string
	// dir - строка - подкаталог (по ней переходим, а не выбираем файл).
	dir bool
}

// pickerEntries возвращает содержимое каталога для диалога: подкаталоги,
// затем файлы с расширениями exts (без учёта регистра), каждый список по
// алфавиту. Скрытые имена пропускаются.
func pickerEntries(dir string, exts []string) ([]pickerEntry, error) {
	list, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var dirs, files []pickerEntry
	for _, e := range list {
		name := e.Name()
		if name == "" || strings.HasPrefix(name, ".") {
			continue
		}
		isDir := e.IsDir()
		if !isDir && e.Type()&os.ModeSymlink != 0 {
			// Симлинк на каталог показываем каталогом: обои часто
			// лежат ссылкой в ~/Pictures.
			if st, statErr := os.Stat(filepath.Join(dir, name)); statErr == nil {
				isDir = st.IsDir()
			}
		}
		if isDir {
			dirs = append(dirs, pickerEntry{name: name, dir: true})
			continue
		}
		if pickerMatchExt(name, exts) {
			files = append(files, pickerEntry{name: name})
		}
	}
	byName := func(items []pickerEntry) {
		sort.Slice(items, func(i, j int) bool {
			return strings.ToLower(items[i].name) <
				strings.ToLower(items[j].name)
		})
	}
	byName(dirs)
	byName(files)
	return append(dirs, files...), nil
}

// pickerMatchExt сообщает, что имя файла имеет одно из расширений exts
// (сравнение без учёта регистра: .PNG == .png).
func pickerMatchExt(name string, exts []string) bool {
	ext := filepath.Ext(name)
	if ext == "" {
		return false
	}
	for _, want := range exts {
		if strings.EqualFold(ext, want) {
			return true
		}
	}
	return false
}

// pickerStartDir возвращает начальный каталог диалога подложки: каталог
// текущего файла подложки, сам каталог, иначе домашний каталог.
func pickerStartDir(wallpaper string) string {
	return pickerStartDirFor(cterm.WallpaperPath(wallpaper))
}

// pickerStartDirFor возвращает начальный каталог диалога по пути к
// файлу: сам файл - его каталог; каталог - он же; пусто - домашний
// каталог пользователя.
func pickerStartDirFor(path string) string {
	if path = strings.TrimSpace(path); path != "" {
		if pickerIsDir(path) {
			return path
		}
		if dir := filepath.Dir(path); pickerIsDir(dir) {
			return dir
		}
	}
	if home, err := os.UserHomeDir(); err == nil && pickerIsDir(home) {
		return home
	}
	return string(os.PathSeparator)
}

// pickerIsDir сообщает, что путь существует и является каталогом.
func pickerIsDir(path string) bool {
	if path == "" {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// pickerIsFile сообщает, что путь существует и является обычным файлом.
func pickerIsFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

// openFontFilePicker открывает выбор файла шрифта (SPEC W2a): тот же
// диалог, что у подложки, но с расширениями cterm.FontFileExtensions.
func openFontFilePicker(win fyne.Window, startDir string,
	apply func(path string)) *widget.PopUp {

	return showFilePicker(win, lang.L("Choose a font file"), startDir,
		cterm.FontFileExtensions(), apply, nil)
}

// filePicker - состояние диалога выбора файла.
//
// Состояние отделено от виджетов (как у colorPicker): навигация и выбор
// проверяются юнит-тестами без разбора дерева модального окна.
type filePicker struct {
	title string
	exts  []string
	apply func(path string)

	// dir - каталог, содержимое которого показано в списке.
	dir string
	// items - строки списка для dir.
	items []pickerEntry

	pop    *widget.PopUp
	path   *keyedEntry
	list   *keyedList
	status *widget.Label
	// listSpacer - «распорка» высоты списка: считается от площади диалога
	// (баг 0142: фиксированные 560x320 оставляли диалог маленьким).
	listSpacer *canvas.Rectangle

	// cancel - обработчик отказа (может быть nil).
	cancel func()
}

// openFilePicker - диалог, созданный showFilePicker (nil - диалога нет).
//
// Нужен тестам (как openSettings у окна настроек): состояние диалога
// живёт в структуре, и без этой ссылки до него не добраться.
var openFilePicker *filePicker

// close закрывает диалог и забывает его.
func (p *filePicker) close() {
	p.pop.Hide()
	if openFilePicker == p {
		openFilePicker = nil
	}
}

// showFilePicker показывает модальный диалог выбора файла и вызывает
// apply по «OK» с путём существующего файла.
//
// cancel (может быть nil) вызывается при отказе: вызывающему бывает нужно
// вернуть свой элемент управления к сохранённому значению.
func showFilePicker(win fyne.Window, title, startDir string, exts []string,
	apply func(path string), cancel func()) *widget.PopUp {

	if win == nil {
		return nil
	}
	p := &filePicker{title: title, exts: exts, apply: apply, cancel: cancel}
	p.build(win)
	p.load(startDir)
	p.pop.Show()
	openFilePicker = p
	win.Canvas().Focus(p.path)
	return p.pop
}

// build собирает содержимое диалога (без загрузки каталога).
func (p *filePicker) build(win fyne.Window) {
	// Esc = «Отмена», Enter = OK (принять путь) — SPEC U13.
	keys := newDialogKeys(p.refuse, p.accept)
	p.path = newKeyedEntry(keys.handle, false)
	p.status = widget.NewLabel("")
	up := newKeyedButtonWithIcon(lang.L("Up"), theme.MoveUpIcon(),
		keys.handle, func() {
			p.load(filepath.Dir(p.dir))
		})
	up.Importance = widget.LowImportance
	p.list = newKeyedList(keys.handle,
		func() int { return len(p.items) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			label, ok := obj.(*widget.Label)
			if !ok || id < 0 || id >= len(p.items) {
				return
			}
			item := p.items[id]
			text := item.name
			if item.dir {
				text += string(os.PathSeparator)
			}
			label.TextStyle = fyne.TextStyle{Monospace: !item.dir}
			label.SetText(text)
		})
	p.list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(p.items) {
			return
		}
		item := p.items[id]
		path := filepath.Join(p.dir, item.name)
		if item.dir {
			p.load(path)
			return
		}
		p.path.SetText(path)
		p.status.SetText("")
	}

	okBtn := newKeyedButton(lang.L("OK"), keys.handle, func() { p.accept() })
	cancelBtn := newKeyedButton(lang.L("Cancel"), keys.handle,
		func() { p.refuse() })
	cancelBtn.Importance = widget.LowImportance
	p.path.OnSubmitted = func(string) { p.accept() }

	// Список в стеке с «распоркой»: у widget.List собственная минимальная
	// высота крошечная, и без распорки модальное окно вышло бы с одной
	// строкой списка.
	p.listSpacer = canvas.NewRectangle(color.Transparent)
	listArea := container.NewStack(p.listSpacer, p.list)
	body := container.NewVBox(
		container.NewBorder(nil, nil, up, nil, p.path),
		widget.NewSeparator(),
		listArea,
		widget.NewSeparator(),
		container.NewHBox(p.status),
	)
	// Общий конструктор диалогов (dialog.go, баг 0139): размер от канвы,
	// список в прокрутке, кнопки всегда видны.
	if d := showAppDialog(win, dialogOpts{
		Title:   p.title,
		Buttons: []fyne.CanvasObject{cancelBtn, okBtn},
		Width:   560,
		Height:  520,
		MinBody: 260,
		Grow:    true,
		Keys:    keys,
	}, body); d != nil {
		p.pop = d.pop
		// Список получает основную площадь диалога (баг 0142: фиксированные
		// 560x320 при экране планшета оставляли диалог маленьким).
		bodyH := d.size.Height - 160
		if bodyH < 240 {
			bodyH = 240
		}
		p.listSpacer.SetMinSize(fyne.NewSize(0, bodyH*0.7))
		p.listSpacer.Refresh()
		if d.scroll != nil {
			d.scroll.Refresh()
		}
	}
}

// load показывает содержимое каталога в списке и в поле пути.
func (p *filePicker) load(dir string) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		dir = string(os.PathSeparator)
	}
	items, err := pickerEntries(dir, p.exts)
	if err != nil {
		// Ошибку не глотаем: без списка непонятно, почему он пуст.
		p.status.SetText(lang.L("Cannot read the directory: ") + err.Error())
		return
	}
	p.dir = dir
	p.items = items
	p.path.SetText(dir)
	if p.list != nil {
		// Строка списка от прежнего каталога не должна оставаться
		// выделенной: под ней уже другой элемент.
		p.list.UnselectAll()
		p.list.Refresh()
	}
	p.status.SetText("")
}

// accept обрабатывает «OK»: файл - выбор, каталог - переход в него.
func (p *filePicker) accept() {
	path := strings.TrimSpace(p.path.Text)
	if path == "" {
		p.status.SetText(lang.L("Choose a file"))
		return
	}
	if pickerIsDir(path) {
		p.load(path)
		return
	}
	if !pickerIsFile(path) {
		p.status.SetText(lang.L("No such file"))
		return
	}
	p.close()
	if p.apply != nil {
		p.apply(path)
	}
}

// refuse закрывает диалог по «Cancel» и сообщает об отказе вызывающему.
func (p *filePicker) refuse() {
	p.close()
	if p.cancel != nil {
		p.cancel()
	}
}

// EOF: "filepick.go"
