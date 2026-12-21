// File: "journal.go"

package fynelog

import (
	"image/color"
	"io"
	"log/slog"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Config - параметры формы журнала.
type Config struct {
	// Capacity - размер кольцевого буфера записей (<=0 - DEFAULT_CAPACITY).
	Capacity int

	// Follow - автопрокрутка к последней записи (по умолчанию false;
	// включается методом SetFollow).
	Follow bool

	// Colors - цвета метки уровня; nil - встроенная палитра.
	Colors map[slog.Level]color.Color
}

// Journal - виджет формы журнала: виртуализованный список записей,
// фильтр, пауза обновления, автопрокрутка, экспорт.
//
// Append можно вызывать из любой горутины: данные попадают в кольцевой
// буфер сразу, а интерфейс обновляется в потоке UI через fyne.Do.
type Journal struct {
	widget.BaseWidget

	store  *Store
	list   *widget.List
	colors map[slog.Level]color.Color

	mu     sync.Mutex
	rows   []Entry // отфильтрованный снимок для отображения
	filter Filter
	paused bool
	follow bool
}

// NewJournal создаёт форму журнала.
func NewJournal(cfg Config) *Journal {
	j := &Journal{
		store:  NewStore(cfg.Capacity),
		colors: cfg.Colors,
		follow: cfg.Follow,
	}
	if j.colors == nil {
		j.colors = defaultColors()
	}
	j.ExtendBaseWidget(j)
	j.list = widget.NewList(
		func() int {
			j.mu.Lock()
			defer j.mu.Unlock()
			return len(j.rows)
		},
		j.createItem,
		j.updateItem,
	)
	j.reload()
	return j
}

// CreateRenderer реализует fyne.Widget: внутри - виртуализованный список.
func (j *Journal) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(j.list)
}

// Append добавляет записи; можно вызывать из любой горутины.
// Возвращает число вытесненных старых записей.
func (j *Journal) Append(entries ...Entry) int {
	dropped := j.store.Append(entries...)
	fyne.Do(j.reload)
	return dropped
}

// Len возвращает число записей в буфере.
func (j *Journal) Len() int { return j.store.Len() }

// ViewLen возвращает число видимых (прошедших фильтр) записей.
func (j *Journal) ViewLen() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return len(j.rows)
}

// SetFilter задаёт фильтр отображения.
func (j *Journal) SetFilter(f Filter) {
	j.mu.Lock()
	j.filter = f
	j.mu.Unlock()
	fyne.Do(j.reload)
}

// Filter возвращает текущий фильтр.
func (j *Journal) Filter() Filter {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.filter
}

// SetPaused включает/выключает паузу обновления: записи продолжают
// копиться в буфер, список перестраивается при снятии паузы.
func (j *Journal) SetPaused(on bool) {
	j.mu.Lock()
	j.paused = on
	j.mu.Unlock()
	if !on {
		fyne.Do(j.reload)
	}
}

// Paused сообщает, включена ли пауза.
func (j *Journal) Paused() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.paused
}

// SetFollow включает автопрокрутку к последней записи.
func (j *Journal) SetFollow(on bool) {
	j.mu.Lock()
	j.follow = on
	j.mu.Unlock()
	if on {
		fyne.Do(func() { j.list.ScrollToBottom() })
	}
}

// Follow сообщает, включена ли автопрокрутка.
func (j *Journal) Follow() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.follow
}

// Clear очищает буфер и вид.
func (j *Journal) Clear() {
	j.store.Clear()
	fyne.Do(j.reload)
}

// Entries возвращает видимые (прошедшие фильтр) записи.
func (j *Journal) Entries() []Entry {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]Entry, len(j.rows))
	copy(out, j.rows)
	return out
}

// Export выгружает видимые записи в w (FormatText/FormatCSV/FormatJSON).
func (j *Journal) Export(w io.Writer, format Format) error {
	return Export(w, j.Entries(), format)
}

// reload перестраивает видимые строки (вызывается в потоке UI).
func (j *Journal) reload() {
	j.mu.Lock()
	if j.paused {
		j.mu.Unlock()
		return
	}
	j.rows = FilterEntries(j.store.Snapshot(), j.filter)
	follow := j.follow
	j.mu.Unlock()

	j.list.Refresh()
	if follow {
		j.list.ScrollToBottom()
	}
}

// createItem создаёт строку списка.
func (j *Journal) createItem() fyne.CanvasObject {
	level := canvas.NewText("", color.White)
	level.TextStyle = fyne.TextStyle{Monospace: true}
	level.TextSize = labelTextSize

	timeL := label("", false)
	source := label("", false)
	message := label("", false)
	message.Truncation = fyne.TextTruncateEllipsis // длинный текст - с "…"

	return container.New(rowLayout{}, level, timeL, source, message)
}

// updateItem заполняет строку записью.
func (j *Journal) updateItem(i widget.ListItemID, o fyne.CanvasObject) {
	j.mu.Lock()
	if i < 0 || i >= len(j.rows) {
		j.mu.Unlock()
		return
	}
	e := j.rows[i]
	j.mu.Unlock()

	box, ok := o.(*fyne.Container)
	if !ok || len(box.Objects) != 4 {
		return
	}
	level, ok1 := box.Objects[0].(*canvas.Text)
	timeL, ok2 := box.Objects[1].(*widget.Label)
	source, ok3 := box.Objects[2].(*widget.Label)
	message, ok4 := box.Objects[3].(*widget.Label)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return
	}

	level.Text = LevelLabel(e.Level)
	if c, ok := j.colors[e.Level]; ok {
		level.Color = c
	}

	if e.Time.IsZero() {
		timeL.SetText("")
	} else {
		timeL.SetText(e.Time.Format("15:04:05.000"))
	}
	if e.Source == "" {
		source.SetText("")
	} else {
		source.SetText(escapeLogString(e.Source) + ":")
	}
	message.SetText(escapeLogString(e.Message) + fieldsText(e.Fields))

	// Пересчитать раскладку переиспользованного шаблона: widget.List
	// задаёт строке размер до заполнения текстом, а Container.Resize при
	// неизменном размере раскладку не повторяет (баг 0007).
	box.Refresh()
}

// rowFields - число полей строки журнала (уровень, время, источник,
// сообщение).
const rowFields = 4

// levelColumnSample - самый широкий уровень: колонка уровня выровнена по
// нему, чтобы время начиналось в одной точке у всех строк.
const levelColumnSample = "ERROR"

// timeColumnSample - формат времени строки: колонка времени выровнена по
// нему, а не по конкретному значению.
const timeColumnSample = "15:04:05.000"

// sourceWidthDiv - во сколько раз источник может быть уже строки;
// более длинный источник обрезается.
const sourceWidthDiv = 4

// rowLayout - раскладка строки журнала: уровень, время, источник,
// сообщение слева направо; сообщение занимает остаток строки и
// обрезается по её краю.
//
// Ширины берутся по фактическому тексту (fyne.MeasureText в моноширинном
// шрифте), а не из MinSize: widget.Label с Truncation=Clip возвращает в
// MinSize только отступы, и HBox укладывал все поля в одну точку - тексты
// налезали друг на друга (баг 0007).
type rowLayout struct{}

// MinSize возвращает минимальный размер строки.
func (rowLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) != rowFields {
		return fyne.NewSize(0, 0)
	}

	pad := theme.Current().Size(theme.SizeNamePadding)
	min := fyne.NewSize(0, 0)
	for _, o := range objs {
		m := o.MinSize()
		min.Width += m.Width + pad
		min.Height = fyne.Max(min.Height, m.Height)
	}
	return min
}

// Layout раскладывает поля строки по ширине size.
func (rowLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) != rowFields {
		return
	}

	pad := theme.Current().Size(theme.SizeNamePadding)
	widths := [rowFields]float32{}
	widths[0] = fyne.Max(objs[0].MinSize().Width,
		fyne.MeasureText(levelColumnSample, labelTextSize, monoStyle).Width)
	if l, ok := objs[1].(*widget.Label); ok {
		widths[1] = labelWidth(timeColumnSample, l.Text != "")
	}
	if l, ok := objs[2].(*widget.Label); ok {
		widths[2] = labelWidth(l.Text, l.Text != "")
		if limit := size.Width / sourceWidthDiv; widths[2] > limit {
			widths[2] = limit
		}
	}

	x := float32(0)
	for i, o := range objs {
		w := widths[i]
		if i == rowFields-1 { // сообщение занимает остаток строки
			w = size.Width - x
		}
		if w < 0 {
			w = 0
		}
		o.Move(fyne.NewPos(x, 0))
		o.Resize(fyne.NewSize(w, size.Height))
		if i != rowFields-1 && w > 0 {
			x += w + pad
		}
	}
}

// monoStyle - стиль шрифта строки журнала.
var monoStyle = fyne.TextStyle{Monospace: true}

// textSize - размер шрифта widget.Label по текущей теме.
func textSize() float32 { return theme.Current().Size(theme.SizeNameText) }

// labelWidth возвращает ширину, нужную widget.Label для текста: кроме
// самой строки метка занимает внутренние отступы темы (RichText).
// present=false - поля нет и ширины оно не требует.
func labelWidth(text string, present bool) float32 {
	if !present {
		return 0
	}
	th := theme.Current()
	return fyne.MeasureText(text, textSize(), monoStyle).Width +
		2*th.Size(theme.SizeNameInnerPadding)
}

// fieldsText возвращает " key=value" для полей записи.
func fieldsText(fields []Field) string {
	if len(fields) == 0 {
		return ""
	}
	out := ""
	for _, f := range fields {
		out += " " + escapeLogString(f.Key) + "=" + escapeLogString(f.Value)
	}
	return out
}

// label создаёт моноширинную метку без переноса: текст обрезается по
// ширине, выделенной раскладкой строки.
func label(text string, bold bool) *widget.Label {
	l := widget.NewLabelWithStyle(text, fyne.TextAlignLeading,
		fyne.TextStyle{Monospace: true, Bold: bold})
	l.Wrapping = fyne.TextWrapOff
	l.Truncation = fyne.TextTruncateClip
	return l
}

// labelTextSize - размер шрифта строки журнала (pt).
const labelTextSize = 12

// defaultColors - встроенная палитра уровней (NRGBA).
func defaultColors() map[slog.Level]color.Color {
	return map[slog.Level]color.Color{
		slog.LevelDebug: color.NRGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff},
		slog.LevelInfo:  color.NRGBA{R: 0xd0, G: 0xd0, B: 0xd0, A: 0xff},
		slog.LevelWarn:  color.NRGBA{R: 0xe0, G: 0xa0, B: 0x20, A: 0xff},
		slog.LevelError: color.NRGBA{R: 0xe0, G: 0x50, B: 0x50, A: 0xff},
	}
}

// EOF: "journal.go"
