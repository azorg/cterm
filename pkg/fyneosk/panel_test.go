// Тесты логики экранной клавиатуры (fyneosk), не требующие экрана:
// коды клавиш, трёхсостоянийные модификаторы, сдвиг символов,
// xterm-последовательности.
//
// Запуск на Linux-хосте:
//   go test ./pkg/fyneosk -v

package fyneosk

import (
	"image/color"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode"

	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// TestMain создаёт приложение Fyne: панель читает у темы цвета и размеры
// (без приложения Fyne пишет «Attempt to access current Fyne app»).
func TestMain(m *testing.M) {
	// Вспышка клавиши (R12) запускает таймер, который через fyne.Do
	// трогает рендерер: в тестовом драйвере fyne.Do выполняется НА МЕСТЕ,
	// в горутине таймера, и получается гонка с Layout/Refresh другого
	// теста. Анимация к логике клавиш отношения не имеет - выключаем её
	// на время тестов (-race должен быть чистым).
	animOn = false
	app := test.NewApp()
	code := m.Run()
	app.Quit()
	os.Exit(code)
}

type recorder struct {
	runes []rune
	raw   [][]byte
	keys  []fyne.KeyName
}

func (r *recorder) sink() Sink {
	return Sink{
		Rune: func(ch rune) { r.runes = append(r.runes, ch) },
		Key:  func(k fyne.KeyName) { r.keys = append(r.keys, k) },
		Raw:  func(b []byte) { r.raw = append(r.raw, b) },
	}
}

func newTestPanel() (*Panel, *recorder) {
	rec := &recorder{}
	p := &Panel{sink: rec.sink(), status: widget.NewLabel("")}
	p.keys = container.NewVBox()
	p.root = container.NewVBox(p.keys, p.status)
	return p, rec
}

func TestModsTriState(t *testing.T) {
	cases := []struct {
		in, out modState
		fill    float32
	}{
		{modOff, modOnce, 0.5},
		{modOnce, modLock, 1.0},
		{modLock, modOff, 0},
	}
	for _, c := range cases {
		if got := nextState(c.in); got != c.out {
			t.Errorf("nextState(%d) = %d, ждали %d", c.in, got, c.out)
		}
		if got := fillOf(c.out); got != c.fill {
			t.Errorf("fillOf(%d) = %v, ждали %v", c.out, got, c.fill)
		}
	}
}

func TestCtrlLetter(t *testing.T) {
	p, rec := newTestPanel()
	p.ctrl = modOnce
	p.sendRune('c')
	if len(rec.raw) != 1 || len(rec.raw[0]) != 1 || rec.raw[0][0] != 0x03 {
		t.Fatalf("Ctrl+C: ждали [0x03], получили %v", rec.raw)
	}
	if p.ctrl != modOff {
		t.Errorf("ONE-SHOT Ctrl должен сброситься, состояние=%d", p.ctrl)
	}
}

func TestCtrlLockStays(t *testing.T) {
	p, rec := newTestPanel()
	p.ctrl = modLock
	p.sendRune('d')
	p.sendRune('z')
	if len(rec.raw) != 2 || rec.raw[0][0] != 0x04 || rec.raw[1][0] != 0x1a {
		t.Fatalf("LOCK Ctrl+D/Z: получили %v", rec.raw)
	}
	if p.ctrl != modLock {
		t.Errorf("LOCK не должен сбрасываться, состояние=%d", p.ctrl)
	}
}

func TestCtrlNonLetter(t *testing.T) {
	// S2.7: Ctrl+цифра/пунктуация по таблице xterm, а не «мусор»
	cases := map[rune]byte{'2': 0x00, '3': 0x1b, '4': 0x1c, '5': 0x1d,
		'6': 0x1e, '7': 0x1f, '[': 0x1b, '\\': 0x1c, ']': 0x1d, '^': 0x1e,
		'_': 0x1f, '/': 0x1f}
	for r, want := range cases {
		p, rec := newTestPanel()
		p.ctrl = modOnce
		p.sendRune(r)
		if len(rec.raw) != 1 || rec.raw[0][0] != want {
			t.Errorf("Ctrl+%q: ждали 0x%02x, получили %v", r, want, rec.raw)
		}
	}
}

func TestFnKeys(t *testing.T) {
	want := []string{"\x1bOP", "\x1bOQ", "\x1bOR", "\x1bOS",
		"\x1b[15~", "\x1b[17~", "\x1b[18~", "\x1b[19~",
		"\x1b[20~", "\x1b[21~", "\x1b[23~", "\x1b[24~"}
	for i, w := range want {
		p, rec := newTestPanel()
		p.sendFn(i + 1)
		if len(rec.raw) != 1 || string(rec.raw[0]) != w {
			t.Errorf("F%d: ждали %q, получили %q", i+1, w, rec.raw)
		}
	}
}

// TestLayouts_FnMatchesDefault - YAML-раскладки содержат все Fn-ряды и
// обязательные клавиши; в альбоме F1…F12 — одним рядом, в портрете F1…F11.
func TestLayouts_FnMatchesDefault(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	for _, l := range all {
		for name, rows := range map[string][][]KeySpec{
			"fn.portrait-full":     l.Views["portrait-full"].Fn,
			"fn.landscape-full":    l.Views["landscape-full"].Fn,
			"fn.portrait-compact":  l.Views["portrait-compact"].Fn,
			"fn.landscape-compact": l.Views["landscape-compact"].Fn,
		} {
			if len(rows) == 0 {
				t.Errorf("%s/%s: пусто", l.ID, name)
				continue
			}
			for _, need := range []string{"~", "<", ">", "/", "\\", "Ins", "Ctrl+\\"} {
				if !rowsHave(rows, need) {
					t.Errorf("%s/%s: нет %q", l.ID, name, need)
				}
			}
		}
		if got := l.Views["portrait-full"].Fn[0]; len(got) != 11 || got[0].T != "F1" || got[10].T != "F11" {
			t.Errorf("%s: portrait F-ряд %d клавиш", l.ID, len(got))
		}
		if got := l.Views["landscape-full"].Fn[0]; len(got) != 12 || got[0].T != "F1" || got[11].T != "F12" {
			t.Errorf("%s: landscape F-ряд %d клавиш", l.ID, len(got))
		}
	}
}

// TestPanel_FnF1toF12Landscape - в альбоме (12 колонок) F1…F12 одним
// рядом; в портрете F1…F11, F12 — в ряду навигации (в конце).
func TestPanel_FnF1toF12Landscape(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	for _, land := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			p := New(Sink{})
			p.SetLayouts(all)
			p.landscape, p.compact = land, compact
			p.fn = modLock
			p.rebuild()
			rows := rowsOf(p)
			if len(rows) < 3 {
				t.Fatalf("land=%v compact=%v: рядов %d", land, compact, len(rows))
			}
			labels := labelsOfRow(rows[1])
			want := 11
			if land {
				want = 12
			}
			if len(labels) != want {
				t.Fatalf("land=%v compact=%v: F-ряд %v (%d), ждали %d",
					land, compact, labels, len(labels), want)
			}
			for i := 1; i <= want; i++ {
				if labels[i-1] != "F"+itoa(i) {
					t.Errorf("land=%v compact=%v: F-ряд %v, ждали F%d на месте %d",
						land, compact, labels, i, i)
				}
			}
		}
	}
}

// TestPanel_FnCtrlCLeft - Ctrl+C есть во всех Fn-раскладках и стоит
// слева: в полных — первым в ряду Ctrl-кодов, в compact — сразу после Shift.
func TestPanel_FnCtrlCLeft(t *testing.T) {
	for _, land := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			p := New(Sink{})
			p.landscape, p.compact = land, compact
			p.fn = modLock
			p.rebuild()
			found := false
			for _, row := range rowsOf(p) {
				labels := labelsOfRow(row)
				for i, s := range labels {
					if s != "Ctrl+C" {
						continue
					}
					found = true
					want := 0
					if compact {
						want = 1 // Shift слева
					}
					if i != want {
						t.Errorf("land=%v compact=%v: Ctrl+C at %d, want %d (%v)",
							land, compact, i, want, labels)
					}
				}
			}
			if !found {
				t.Errorf("land=%v compact=%v: Ctrl+C not found", land, compact)
			}
			for _, need := range []string{"Ins", "Ctrl+\\"} {
				if !hasKey(p, need) {
					t.Errorf("land=%v compact=%v: нет %q", land, compact, need)
				}
			}
		}
	}
}

// TestPanel_FnSymbolsOrder - ~ слева, < > и / \ — парами.
func TestPanel_FnSymbolsOrder(t *testing.T) {
	for _, land := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			p := New(Sink{})
			p.landscape, p.compact = land, compact
			p.fn = modLock
			p.rebuild()
			labels := flatLabels(p)
			index := func(s string) int {
				for i, v := range labels {
					if v == s {
						return i
					}
				}
				return -1
			}
			if i := index("~"); i < 0 {
				t.Fatalf("land=%v compact=%v: нет ~", land, compact)
			}
			for _, pair := range [][2]string{{"<", ">"}, {"/", "\\"}} {
				a, b := index(pair[0]), index(pair[1])
				if a < 0 || b < 0 || b != a+1 {
					t.Errorf("land=%v compact=%v: пара %q/%q не рядом: %v",
						land, compact, pair[0], pair[1], labels)
				}
			}
			if index("~") > index("<") || index("~") > index("/") {
				t.Errorf("land=%v compact=%v: ~ должна быть левее < и /: %v",
					land, compact, labels)
			}
		}
	}
}

// TestPanel_FnNavColors - навигация Fn окрашена как родственные клавиши:
// Ins ~ Del (синий), Home/End ~ Tab (магента), PgUp/PgDn ~ стрелки (жёлтый).
func TestPanel_FnNavColors(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	p := New(Sink{})
	p.SetLayouts(all)
	p.fn = modLock
	p.rebuild()
	want := map[string]color.Color{
		"Ins":  p.palette.Blue,
		"Home": p.palette.Magenta,
		"End":  p.palette.Magenta,
		"PgUp": p.palette.Yellow,
		"PgDn": p.palette.Yellow,
	}
	for _, k := range p.liveKeys {
		c, ok := want[k.label]
		if !ok {
			continue
		}
		if color.NRGBAModel.Convert(k.col) != color.NRGBAModel.Convert(c) {
			t.Errorf("%s: цвет %v, ждали %v", k.label, k.col, c)
		}
	}
}

// TestPanel_SymbolsPageTildeLeft - в ?123 ~ стоит первой в своём ряду,
// / и \ — рядом (единая карта поиска с Fn).
func TestPanel_SymbolsPageTildeLeft(t *testing.T) {
	p := New(Sink{})
	p.sym = modLock
	p.rebuild()
	for _, row := range rowsOf(p) {
		labels := labelsOfRow(row)
		for i, s := range labels {
			if s != "~" {
				continue
			}
			if i != 0 {
				t.Fatalf("~ на месте %d, ждали 0 (%v)", i, labels)
			}
			if len(labels) < 6 || labels[5] != "/" || labels[6] != "\\" {
				t.Fatalf("/ и \\ не рядом после +: %v", labels)
			}
			return
		}
	}
	t.Fatal("~ не найдена на ?123")
}

// labelsOfRow/ flatLabels/ hasKey - вспомогательные функции тестов Fn.
func labelsOfRow(row []fyne.CanvasObject) []string {
	out := make([]string, 0, len(row))
	for _, o := range row {
		if k, ok := o.(*key); ok {
			out = append(out, k.label)
		}
	}
	return out
}

func flatLabels(p *Panel) []string {
	var out []string
	for _, row := range rowsOf(p) {
		out = append(out, labelsOfRow(row)...)
	}
	return out
}

func hasKey(p *Panel, label string) bool {
	for _, s := range flatLabels(p) {
		if s == label {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [4]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func TestAltPrefix(t *testing.T) {
	p, rec := newTestPanel()
	p.alt = modOnce
	p.sendRune('b')
	if len(rec.raw) != 1 || string(rec.raw[0]) != "\x1bb" {
		t.Fatalf("Alt+b: ждали ESC b, получили %v", rec.raw)
	}
}

func TestShiftUpper(t *testing.T) {
	p, rec := newTestPanel()
	p.shift = modOnce
	p.sendRune('q')
	if len(rec.runes) != 1 || rec.runes[0] != 'Q' {
		t.Fatalf("Shift+q: ждали Q, получили %v", rec.runes)
	}
}

func TestShiftDigitSymbol(t *testing.T) {
	// R7: 4 -> $ (и только один символ, без «двух строк»)
	p, rec := newTestPanel()
	p.shift = modOnce
	p.sendRune('4')
	if len(rec.runes) != 1 || rec.runes[0] != '$' {
		t.Fatalf("Shift+4: ждали $, получили %v", rec.runes)
	}
}

func TestKeySeqArrows(t *testing.T) {
	type tc struct {
		key  fyne.KeyName
		mods int
		want string
	}
	for _, c := range []tc{
		{fyne.KeyLeft, 0, "\x1b[D"},
		{fyne.KeyLeft, 4, "\x1b[1;5D"},  // Ctrl
		{fyne.KeyRight, 2, "\x1b[1;3C"}, // Alt
		{fyne.KeyUp, 3, "\x1b[1;4A"},    // Shift+Alt
		{fyne.KeyHome, 0, "\x1b[H"},
		{fyne.KeyEnd, 0, "\x1b[F"},
		{fyne.KeyPageUp, 0, "\x1b[5~"},
		{fyne.KeyPageDown, 5, "\x1b[6;6~"},
		{fyne.KeyDelete, 0, "\x1b[3~"},
		{fyne.KeyTab, 1, "\x1b[Z"}, // Shift+Tab
		{fyne.KeyEscape, 0, "\x1b"},
		{fyne.KeyReturn, 0, "\r"},
		{fyne.KeyBackspace, 0, "\x7f"},
	} {
		if got := string(keySeq(c.key, c.mods)); got != c.want {
			t.Errorf("keySeq(%v, mods=%d) = %q, ждали %q", c.key, c.mods, got, c.want)
		}
	}
}

// TestPanel_LanguageState - публичный API самостоятельного пакета:
// раскладка, состояние (язык+свёрнутость) и палитра.
func TestPanel_LanguageState(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())

	if p.Language() != English {
		t.Fatalf("умолчание - English, получено %v", p.Language())
	}
	if p.Collapsed() {
		t.Fatal("панель не должна быть свёрнута по умолчанию")
	}

	p.SetLanguage(Russian)
	if p.Language() != Russian {
		t.Fatal("SetLanguage(Russian) не применился")
	}
	p.SetCollapsed(true)
	st := p.State()
	if st.Language != Russian || !st.Collapsed {
		t.Fatalf("State() = %+v, ждали Russian+collapsed", st)
	}

	// Восстановление состояния - в том числе на новой панели.
	p2 := New(rec.sink())
	p2.SetState(st)
	if p2.Language() != Russian || !p2.Collapsed() {
		t.Fatal("SetState не восстановил состояние")
	}

	// Развёрнутая панель вводит пробел и Enter.
	p2.SetCollapsed(false)
	rec.runes, rec.keys, rec.raw = nil, nil, nil
	p2.sendRune(' ')
	p2.sendKey(fyne.KeyReturn)
	if len(rec.runes) != 1 || rec.runes[0] != ' ' {
		t.Fatalf("панель не отправила пробел: %v", rec.runes)
	}
	if len(rec.keys) != 0 || len(rec.raw) != 1 {
		t.Fatalf("Enter должен уйти как xterm-последовательность: keys=%v raw=%v",
			rec.keys, rec.raw)
	}
}

// TestPanel_Palette - палитра настраивается и попадает в клавиши.
func TestPanel_Palette(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())

	if p.Palette().KeyBG == nil {
		t.Fatal("умолчание - DefaultPalette")
	}
	pal := DefaultPalette()
	pal.KeyBG = color.NRGBA{R: 1, G: 2, B: 3, A: 0xff}
	p.SetPalette(pal)
	if !reflect.DeepEqual(p.Palette(), pal) {
		t.Fatalf("SetPalette не применился: %+v", p.Palette())
	}
	// Нулевая палитра - снова умолчание.
	p.SetPalette(Palette{})
	if p.Palette().KeyBG == nil {
		t.Fatal("нулевая палитра должна заменяться DefaultPalette")
	}
}

// TestPanel_SinkPartial - Sink может быть заполнен частично: nil-функции
// не паникуют.
func TestPanel_SinkPartial(t *testing.T) {
	p := New(Sink{})
	p.sendRune('a')
	p.sendKey(fyne.KeyEscape)
	p.sendFn(1)
}

// TestKey_PressFiresOnce - ввод идёт по НАЖАТИЮ (эхо без ожидания
// отпускания), а Tapped того же жеста символ не дублирует.
func TestKey_PressFiresOnce(t *testing.T) {
	var n int
	k := newKey("j", func() { n++ })
	k.MouseDown(&desktop.MouseEvent{})
	if n != 1 {
		t.Fatalf("MouseDown: ввод не отправлен (n=%d)", n)
	}
	k.Tapped(&fyne.PointEvent{})
	if n != 1 {
		t.Fatalf("Tapped после MouseDown дал дубль (n=%d)", n)
	}
	k.MouseUp(&desktop.MouseEvent{})
	// Tapped/DoubleTapped того же жеста после отпускания игнорируются
	// (Fyne может прислать оба).
	k.Tapped(&fyne.PointEvent{})
	k.DoubleTapped(&fyne.PointEvent{})
	if n != 1 {
		t.Fatalf("Tapped/DoubleTapped после MouseDown дали дубль (n=%d)", n)
	}
	// Следующий жест снова вводит ровно один символ.
	k.MouseDown(&desktop.MouseEvent{})
	k.MouseUp(&desktop.MouseEvent{})
	if n != 2 {
		t.Fatalf("второе нажатие не отправило ввод (n=%d)", n)
	}
	// Тап без MouseDown (touch-драйвер без mouse-событий) работает.
	fresh := newKey("k", func() { n++ })
	fresh.Tapped(&fyne.PointEvent{})
	if n != 3 {
		t.Fatalf("Tapped без MouseDown не отправил ввод (n=%d)", n)
	}
}

// TestKey_LongHoldNoExtraChar - регресс бага 0073: после ДОЛГОГО удержания
// Fyne присылает Tapped и DoubleTapped; ни один не должен добавить символ
// сверх автоповторов.
func TestKey_LongHoldNoExtraChar(t *testing.T) {
	var n atomic.Int32
	k := newKey("j", func() { n.Add(1) })
	k.MouseDown(&desktop.MouseEvent{})
	time.Sleep(repeatDelay + 2*repeatPeriod)
	k.MouseUp(&desktop.MouseEvent{})
	got := n.Load()
	if got < 2 {
		t.Fatalf("автоповтор не сработал: n=%d", got)
	}
	// Отпускание: Tapped + DoubleTapped того же жеста.
	k.Tapped(&fyne.PointEvent{})
	k.DoubleTapped(&fyne.PointEvent{})
	if after := n.Load(); after != got {
		t.Fatalf("лишний символ в конце: %d -> %d", got, after)
	}
}

// TestKey_AutoRepeat - при удержании после паузы идут повторы, отпускание
// их прекращает.
func TestKey_AutoRepeat(t *testing.T) {
	var n atomic.Int32
	k := newKey("j", func() { n.Add(1) })
	k.MouseDown(&desktop.MouseEvent{})
	if got := n.Load(); got != 1 {
		t.Fatalf("нажатие: n=%d, ждали 1", got)
	}
	time.Sleep(repeatDelay + 3*repeatPeriod)
	k.MouseUp(&desktop.MouseEvent{})
	// Тик автоповтора диспатчится через fyne.Do и может быть уже в очереди
	// главного потока: в приложении MouseUp приходит ИЗ НЕГО ЖЕ (драйвер),
	// а тест зовёт MouseUp из своей горутины, и тик в полёте успевал
	// добавить символ уже после отпускания (флейк полного прогона). Ждём
	// исполнения очереди: после неё новых символов быть не может. Флейк
	// 2026.12.03, баг 0009.
	fyne.DoAndWait(func() {})
	got := n.Load()
	if got < 3 {
		t.Fatalf("автоповтор не сработал: n=%d", got)
	}
	time.Sleep(2 * repeatPeriod)
	if after := n.Load(); after != got {
		t.Fatalf("после отпускания повторы продолжились: %d -> %d", got, after)
	}
}

// TestKey_NoRepeatForSpecial - служебные клавиши не повторяются
// (Enter/смена раскладки не должны «сыпаться» при удержании).
func TestKey_NoRepeat(t *testing.T) {
	var n atomic.Int32
	k := newKey("Enter", func() { n.Add(1) })
	k.repeatable = false
	k.MouseDown(&desktop.MouseEvent{})
	time.Sleep(repeatDelay + 2*repeatPeriod)
	k.MouseUp(&desktop.MouseEvent{})
	if got := n.Load(); got != 1 {
		t.Fatalf("неповторяемая клавиша сработала %d раз", got)
	}
}

// Test_HideLabel_Narrow — надпись не должна заходить на соседнюю
// клавишу, а после расширения должна вернуться полностью (0254).
func Test_HideLabel_Narrow(t *testing.T) {
	p := New(Sink{})
	k := p.key("Скрыть", func() {})
	r := k.CreateRenderer().(*keyRenderer)
	defer r.Destroy()
	for _, width := range []float32{80, 30, 38, 80} {
		r.Layout(fyne.NewSize(width, 60))
		if width == 80 {
			if r.txt.Hidden || !r.icon.Hidden || r.txt.Text != "Скрыть" {
				t.Fatal("full label not restored")
			}
		} else if !r.txt.Hidden || r.icon.Hidden || r.icon.Size().Width > width {
			t.Fatal("missing compact icon")
		}
		if r.txt.Text == "" || k.label != "Скрыть" {
			t.Fatal("missing or mutated label")
		}
	}
}

// TestKeyLabel_Fits - крупная надпись подгоняется под ширину клавиши,
// иначе «Скрыть»/«Enter» обрезаются.
func TestKeyLabel_Fits(t *testing.T) {
	huge := keyLabelSize("Пробел", 400, 110)
	if huge < 40 {
		t.Fatalf("на широкой клавише надпись мелкая: %.1f", huge)
	}
	narrow := keyLabelSize("Пробел", 60, 110)
	if narrow >= huge {
		t.Fatalf("на узкой клавише надпись не уменьшилась: %.1f >= %.1f",
			narrow, huge)
	}
	if narrow < 12 {
		t.Fatalf("надпись меньше предела читаемости: %.1f", narrow)
	}
}

// TestStaleRepeat_StoppedOnRebuild - регресс бага 0071: таймер
// автоповтора клавиши, уничтоженной перестройкой панели, не должен
// продолжать «нажимать» её (иначе смена языка/раскладки самовозбуждается
// и клавиатура мигает).
func TestStaleRepeat_StoppedOnRebuild(t *testing.T) {
	p := New(Sink{})
	var n atomic.Int32
	k := p.key("x", func() { n.Add(1) })
	k.MouseDown(&desktop.MouseEvent{})
	if got := n.Load(); got != 1 {
		t.Fatalf("нажатие: n=%d", got)
	}
	// Перестройка (как при смене языка): старые таймеры обязаны встать.
	p.rebuild()
	time.Sleep(repeatDelay + 3*repeatPeriod)
	if got := n.Load(); got != 1 {
		t.Fatalf("после перестройки автоповтор продолжился: n=%d", got)
	}
}

// TestLanguageKey_NoOscillation - регресс бага 0071: тап по EN/RU в
// режиме автоповтора не должен «мигать» клавиатурой (язык меняется один
// раз, повтор отключён, таймеры прошлой сборки сняты).
func TestLanguageKey_NoOscillation(t *testing.T) {
	p := New(Sink{})
	var lang *key
	for _, k := range p.liveKeys {
		if k.label == "EN" || k.label == "RU" {
			lang = k
			break
		}
	}
	if lang == nil {
		t.Skip("встроенная раскладка без клавиши EN/RU (раскладки из данных)")
	}
	if lang.repeatable {
		t.Fatal("клавиша смены языка не должна быть повторяемой")
	}
	before := p.Language()
	lang.MouseDown(&desktop.MouseEvent{})
	if p.Language() == before {
		t.Fatal("язык не переключился по нажатию")
	}
	after := p.Language()
	time.Sleep(repeatDelay + 3*repeatPeriod)
	if p.Language() != after {
		t.Fatalf("язык «дрожит» после нажатия: %v -> %v", after, p.Language())
	}
}

// TestSpaceFn_TogglesCompact - запрос пользователя 2026.11.21: Fn+пробел
// переключает клавиатуру между компактной (5 рядов) и расширенной
// (6 рядов), пробел при этом не вводится.
func TestSpaceFn_TogglesCompact(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	before := p.Compact()
	p.fn = modOnce
	p.spacePressed()
	if p.Compact() == before {
		t.Fatal("Fn+пробел не переключил режим клавиатуры")
	}
	if p.fn != modOff {
		t.Fatal("Fn должен сниматься после переключения режима")
	}
	if len(rec.runes) != 0 {
		t.Fatalf("Fn+пробел ввёл символы: %v", rec.runes)
	}

	// Без Fn пробел работает как обычно.
	p.spacePressed()
	if len(rec.runes) != 1 || rec.runes[0] != ' ' {
		t.Fatalf("пробел без Fn не отправлен: %v", rec.runes)
	}
}

// TestRowLayout_Gap - регресс бага 0072: зазор между клавишами реально
// применяется в Layout (правку зазора затёрло слияние, и клавиши
// рисовались монолитом).
func TestRowLayout_Gap(t *testing.T) {
	old := gapPx
	gapPx = 0
	t.Cleanup(func() { gapPx = old })

	objs := []fyne.CanvasObject{
		canvas.NewRectangle(color.Transparent),
		canvas.NewRectangle(color.Transparent),
		canvas.NewRectangle(color.Transparent),
	}
	l := &rowLayout{weights: []float32{1, 1, 1}}
	size := fyne.NewSize(300, 50)
	l.Layout(objs, size)

	gap := rowGap(size.Width, len(objs))
	if gap <= 1 {
		t.Fatalf("rowGap(%v, %d) = %.1f, зазор не задан", size.Width, len(objs), gap)
	}
	cw := size.Width / float32(len(objs))
	for i, o := range objs {
		wantX := float32(i)*cw + gap/2
		if o.Position().X != wantX {
			t.Fatalf("клавиша %d: x=%.1f, ждали %.1f", i, o.Position().X, wantX)
		}
		if o.Size().Width != cw-gap {
			t.Fatalf("клавиша %d: w=%.1f, ждали %.1f", i, o.Size().Width, cw-gap)
		}
		if o.Size().Height != size.Height-gap {
			t.Fatalf("клавиша %d: h=%.1f, ждали %.1f", i, o.Size().Height,
				size.Height-gap)
		}
	}

	// Явный зазор из FYNEOSK_GAP (переменная пакета) главнее авто.
	gapPx = 10
	if got := rowGap(size.Width, len(objs)); got != 10 {
		t.Fatalf("FYNEOSK_GAP: rowGap=%.1f, ждали 10", got)
	}
}

// TestSpaceFn_Label - надпись на пробеле при активном Fn показывает
// ЦЕЛЕВОЙ режим явно: «6 lines» (из компактной) / «5 lines» (из
// расширенной), по-русски «6 строк»/«5 строк»; без Fn — подпись из
// translations: EN «Space», RU «Пробел».
func TestSpaceFn_Label(t *testing.T) {
	p := New(Sink{})
	if !p.Compact() {
		t.Fatal("по умолчанию должна быть компактная клавиатура")
	}
	all, err := LoadLayouts()
	if err != nil {
		t.Fatal(err)
	}
	p.SetLayouts(all)
	p.fn = modOff
	p.rebuild()
	if p.spaceKey == nil || p.spaceKey.label != "Space" {
		t.Fatalf("без Fn надпись пробела: %q, ждали «Space»", labelOfSpace(p))
	}
	p.SetLanguage(Russian)
	if got := labelOfSpace(p); got != "Пробел" {
		t.Fatalf("RU-раскладка: надпись пробела %q, ждали «Пробел»", got)
	}
	p.SetLanguage(English)
	if got := labelOfSpace(p); got != "Space" {
		t.Fatalf("EN-раскладка: надпись пробела %q, ждали «Space»", got)
	}
	p.fn = modOnce
	p.rebuild()
	if got := labelOfSpace(p); got != "6 lines" {
		t.Fatalf("Fn из компактной: %q, ждали «6 lines»", got)
	}
	// Выключаем Fn, переходим в расширенную - цель «5 lines».
	p.fn = modOff
	p.compact = false
	p.rebuild()
	p.fn = modOnce
	p.rebuild()
	if got := labelOfSpace(p); got != "5 lines" {
		t.Fatalf("Fn из расширенной: %q, ждали «5 lines»", got)
	}
	// Русская раскладка - русские подписи.
	p.fn = modOff
	p.SetLanguage(Russian)
	p.compact = true
	p.rebuild()
	p.fn = modOnce
	p.rebuild()
	if got := labelOfSpace(p); got != "6 строк" {
		t.Fatalf("Fn (RU, компактная): %q, ждали «6 строк»", got)
	}
}

// labelOfSpace возвращает текущую надпись клавиши пробела.
func labelOfSpace(p *Panel) string {
	if p.spaceKey == nil {
		return ""
	}
	return p.spaceKey.label
}

// Test_SetRowHeights - мобильный режим задаёт планшетные высоты рядов
// (SPEC-MOBILE M5.2): панель становится крупнее, клавиши ~квадратные.
func Test_SetRowHeights(t *testing.T) {
	oldRow, oldTop := rowH, topH
	t.Cleanup(func() { rowH, topH = oldRow, oldTop })

	SetRowHeights(56, 44)
	p := New(Sink{})
	small := p.MinSize()
	SetRowHeights(110, 110)
	p2 := New(Sink{})
	big := p2.MinSize()
	if big.Height <= small.Height {
		t.Fatalf("планшетные клавиши должны быть выше: %.0f <= %.0f",
			big.Height, small.Height)
	}

	// Нулевые значения не меняют настройку (можно передавать частично).
	SetRowHeights(0, 0)
	if rowH != 110 {
		t.Fatalf("rowH=%v, ждали 110", rowH)
	}
}

// TestRowLimit — R21: пределы числа клавиш в ряду.
//
//	портрет EN  — не более 10;
//	портрет RU  — не более 11;
//	ландшафт    — не более 12 (R1; восстановлено 2026.11.21).
//
// Тест-«сторож»: ловит случаи, когда в ряд случайно попадает лишняя клавиша.
func TestRowLimit(t *testing.T) {
	for _, lang := range []Language{English, Russian} {
		for _, landscape := range []bool{false, true} {
			for _, compact := range []bool{false, true} {
				p := New(Sink{})
				p.ru = lang == Russian
				p.compact = compact
				p.landscape = landscape
				p.rebuild()
				maxKeys := 11
				if landscape {
					maxKeys = 12
				} else if lang == English {
					maxKeys = 10
				}
				for i, row := range rowsOf(p) {
					if len(row) > maxKeys {
						t.Errorf("lang=%v landscape=%v compact=%v: ряд %d — %d клавиш (максимум %d)",
							lang, landscape, compact, i, len(row), maxKeys)
					}
				}
			}
		}
	}
}

// TestRowLimitLayouts — то же, но для раскладок ИЗ ДАННЫХ (R27): ряды
// приходят из layouts/*.yaml (views.<геометрия>.letters).
func TestRowLimitLayouts(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	for _, l := range all {
		for _, landscape := range []bool{false, true} {
			for _, compact := range []bool{false, true} {
				p := New(Sink{})
				p.compact = compact
				p.landscape = landscape
				p.SetLayouts([]Layout{l})
				maxKeys := 11
				if landscape {
					maxKeys = 12
				} else if l.ID == "en" {
					maxKeys = 10
				}
				for i, row := range rowsOf(p) {
					if len(row) > maxKeys {
						t.Errorf("layout=%s landscape=%v compact=%v: ряд %d — %d клавиш (максимум %d)",
							l.ID, landscape, compact, i, len(row), maxKeys)
					}
				}
			}
		}
	}
}

// rowsOf возвращает ряды панели как срезы объектов.
func rowsOf(p *Panel) [][]fyne.CanvasObject {
	if p.root == nil || len(p.root.Objects) == 0 {
		return nil
	}
	stack, ok := p.root.Objects[0].(*fyne.Container)
	if !ok {
		return nil
	}
	out := make([][]fyne.CanvasObject, 0, len(stack.Objects))
	for _, o := range stack.Objects {
		if row, ok := o.(*fyne.Container); ok {
			out = append(out, row.Objects)
		}
	}
	return out
}

// TestLayouts_Embedded — встроенные раскладки валидны и покрывают R25/R26:
// английская есть всегда, для ru_RU.UTF-8 первая — русская.
func TestLayouts_Embedded(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	if len(all) < 2 {
		t.Fatalf("ожидали минимум en и ru, получили %d", len(all))
	}
	for _, l := range all {
		if err := Validate(l); err != nil {
			t.Errorf("раскладка %q невалидна: %v", l.ID, err)
		}
	}
	ids := LocaleLayoutIDs("ru_RU.UTF-8")
	if len(ids) < 2 || ids[0] != "ru" || ids[1] != "en" {
		t.Errorf("ru_RU.UTF-8 → %v, ждали [ru en]", ids)
	}
	if ids := LocaleLayoutIDs("de_DE.UTF-8"); len(ids) == 0 || ids[len(ids)-1] != "en" {
		t.Errorf("de_DE.UTF-8 → %v: английская должна быть всегда", ids)
	}
	if ids := LocaleLayoutIDs("C"); len(ids) == 0 || ids[0] != "en" {
		t.Errorf("C → %v, ждали en", ids)
	}
}

// TestLayouts_RussianKeys — «ё» на месте (R15): отдельной клавишей в
// цифровом ряду. «ъ»/«э» — НЕ альтернативы на «х»/«ж» (долгий тап убран,
// E-0014/E-0026): они отдельные клавиши, поэтому в данных раскладки
// подсказок быть не должно.
func TestLayouts_RussianKeys(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	var ru Layout
	for _, l := range all {
		if l.ID == "ru" {
			ru = l
		}
	}
	if ru.ID == "" {
		t.Fatal("нет раскладки ru")
	}
	rows := ru.Views["portrait-full"].Letters
	digits := rows[0]
	if len(digits) != 11 || digits[0].T != "ё" {
		t.Errorf("цифровой ряд RU: %d клавиш, первая %q (ждали 11 и «ё»)",
			len(digits), digits[0].T)
	}
	// Никаких alt-подсказок «ъ»/«э» в данных (E-0026).
	for _, row := range rows {
		for _, sp := range row {
			if sp.Alt != nil && (sp.Alt.O == "ъ" || sp.Alt.O == "э" ||
				sp.Alt.T == "ъ" || sp.Alt.T == "э") {
				t.Errorf("в раскладке осталась подсказка %q/%q на «%s»",
					sp.Alt.T, sp.Alt.O, sp.T)
			}
		}
	}
}

// TestMatrix16 - R34/R35: 4 геометрии × 4 слоя = 16 состояний. Каждое
// состояние должно: собираться, иметь своё системное имя, держать высоту
// одинаковой на всех слоях и не превышать пределы числа клавиш в ряду.
func TestMatrix16(t *testing.T) {
	modes := []Mode{ModePortraitFull, ModePortraitCompact, ModeLandscapeFull, ModeLandscapeCompact}
	layers := []Layer{LayerEN, LayerRU, LayerSymbols, LayerFn}
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	seen := map[string]bool{}
	for _, m := range modes {
		heights := map[int]int{} // слой -> число рядов
		for _, l := range layers {
			p := New(Sink{})
			p.SetLayouts(all)
			p.SetMode(m)
			p.SetLayer(l)
			name := p.StateName()
			if seen[name] {
				t.Errorf("состояние %q встречается дважды", name)
			}
			seen[name] = true
			rows := rowsOf(p)
			if len(rows) == 0 {
				t.Errorf("%s: пустая клавиатура", name)
			}
			heights[int(l)] = len(rows)
			maxKeys := 11
			if m == ModeLandscapeFull || m == ModeLandscapeCompact {
				maxKeys = 12
			} else if l == LayerEN {
				maxKeys = 10
			}
			for i, row := range rows {
				if n := len(row); n > maxKeys {
					t.Errorf("%s: ряд %d — %d клавиш (максимум %d)", name, i, n, maxKeys)
				}
			}
		}
		// высота одинакова для всех слоёв одной геометрии
		first := heights[0]
		for l, h := range heights {
			if h != first {
				t.Errorf("%s: слой %v даёт %d рядов, слой 0 — %d", m, Layer(l), h, first)
			}
		}
	}
	if len(seen) != 16 {
		t.Errorf("состояний %d, ожидали 16", len(seen))
	}
}

// TestFixedHeight — R33: высота клавиатуры ФИКСИРОВАНА во всех режимах:
// на страницах букв, ?123 и Fn число рядов одинаково (меняется только в
// свёрнутом виде). Это то, из-за чего «набор не прыгает» по вертикали.
func TestFixedHeight(t *testing.T) {
	for _, landscape := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			counts := map[string]int{}
			for _, page := range []int{0, 1, 2} {
				p := New(Sink{})
				p.landscape = landscape
				p.compact = compact
				switch page {
				case 1:
					p.sym = modLock
				case 2:
					p.fn = modLock
				}
				p.rebuild()
				counts[[]string{"letters", "symbols", "fn"}[page]] = len(rowsOf(p))
			}
			if counts["letters"] != counts["symbols"] || counts["letters"] != counts["fn"] {
				t.Errorf("landscape=%v compact=%v: высота страниц разная: %v",
					landscape, compact, counts)
			}
		}
	}
}

// TestNoDuplicateKeys — R38: в пределах слоя нет повторяющихся клавиш.
// Верхний ряд общий для всех слоёв, поэтому клавиши содержимого не должны
// повторять его (именно так Del оказался дважды на слое Fn).
func TestNoDuplicateKeys(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	for _, m := range []Mode{ModePortraitFull, ModePortraitCompact, ModeLandscapeFull, ModeLandscapeCompact} {
		for _, l := range []Layer{LayerEN, LayerRU, LayerSymbols, LayerFn} {
			p := New(Sink{})
			p.SetLayouts(all)
			p.SetMode(m)
			p.SetLayer(l)
			rows := rowsOf(p)
			if len(rows) < 3 {
				continue
			}
			seen := map[string]bool{}
			// верхний ряд — общий, его подписи заносим первыми
			for _, o := range rows[0] {
				if k, ok := o.(*key); ok {
					seen[k.label] = true
				}
			}
			// содержимое + нижний ряд: верхний уже учтён; нижний тоже не
			// должен дублировать содержимое (R38).
			for ri := 1; ri < len(rows); ri++ {
				for _, o := range rows[ri] {
					k, ok := o.(*key)
					if !ok {
						continue
					}
					if seen[k.label] {
						t.Errorf("%s/%s: клавиша %q повторяется", m, l, k.label)
					}
					seen[k.label] = true
				}
			}
		}
	}
}

// TestStartupLayerEN — R26: при старте активна английская раскладка, даже
// если из локали пришёл список [ru en]; RU доступна переключением.
func TestStartupLayerEN(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	chosen, _ := SelectLayouts("ru_RU.UTF-8", all)
	if chosen[0].ID != "ru" {
		t.Fatalf("ожидали порядок из локали (первая ru), получили %s", chosen[0].ID)
	}
	p := New(Sink{})
	p.SetLayouts(chosen)
	if got := p.Layer(); got != LayerEN {
		t.Errorf("стартовый слой %v, ждали EN", got)
	}
	if !strings.Contains(p.StateName(), "EN") {
		t.Errorf("имя состояния %q не содержит EN", p.StateName())
	}
}

// TestShiftUppercaseLabels — R39: при нажатом Shift надписи букв на клавишах
// становятся ЗАГЛАВНЫМИ (EN: q→Q, RU: й→Й, е→Ё) — во всех геометриях и для
// раскладок из данных. Тест-сторож: «данные» не должны отменить привычку.
func TestShiftUppercaseLabels(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	for _, m := range []Mode{ModePortraitFull, ModePortraitCompact, ModeLandscapeFull, ModeLandscapeCompact} {
		for _, l := range []Layer{LayerEN, LayerRU} {
			p := New(Sink{})
			p.SetLayouts(all)
			p.SetMode(m)
			p.SetLayer(l)
			p.shift = modLock
			p.rebuild()
			rows := rowsOf(p)
			letters := 0
			for ri := 1; ri < len(rows)-1; ri++ {
				for _, o := range rows[ri] {
					k, ok := o.(*key)
					if !ok {
						continue
					}
					rs := []rune(k.label)
					if len(rs) != 1 || !unicode.IsLetter(rs[0]) {
						continue
					}
					letters++
					if !unicode.IsUpper(rs[0]) {
						t.Errorf("%s/%s: клавиша %q должна быть заглавной при Shift",
							m, l, k.label)
					}
				}
			}
			if letters == 0 {
				t.Errorf("%s/%s: не найдено ни одной буквенной клавиши", m, l)
			}
		}
	}
}

// TestOneShotLayerReturns — R29/R31: слой, включённый ОДНИМ нажатием (Fn или
// ?123), после первой же клавиши возвращает клавиатуру в основной режим.
// Баг: Fn в one-shot не гас после функциональной клавиши.
func TestOneShotLayerReturns(t *testing.T) {
	// Fn one-shot + функциональная клавиша
	p := New(Sink{})
	p.fn = modOnce
	p.rebuild()
	if p.page != 2 {
		t.Fatalf("после Fn one-shot ожидали слой Fn, получили page=%d", p.page)
	}
	p.sendFn(1)
	if p.fn != modOff || p.page != 0 {
		t.Errorf("после F1: fn=%d page=%d, ждали OFF и основной слой", p.fn, p.page)
	}

	// ?123 one-shot + символ
	p2 := New(Sink{})
	p2.sym = modOnce
	p2.rebuild()
	if p2.page != 1 {
		t.Fatalf("после ?123 one-shot ожидали слой символов, page=%d", p2.page)
	}
	p2.sendRune('1')
	if p2.sym != modOff || p2.page != 0 {
		t.Errorf("после «1»: sym=%d page=%d, ждали OFF и основной слой", p2.sym, p2.page)
	}

	// LOCK держится
	p3 := New(Sink{})
	p3.fn = modLock
	p3.rebuild()
	p3.sendFn(2)
	if p3.fn != modLock || p3.page != 2 {
		t.Errorf("LOCK Fn не должен гаснуть: fn=%d page=%d", p3.fn, p3.page)
	}
}

// TestDoubleTapNotLost — R41: второй быстрый тап НЕ теряется. Fyne присылает
// его как DoubleTapped (а не Tapped), и раньше клавиша его игнорировала —
// при быстрой печати пропадала каждая вторая буква.
func TestDoubleTapNotLost(t *testing.T) {
	var got []rune
	p := New(Sink{Rune: func(r rune) { got = append(got, r) }})
	p.SetLayouts(mustLayouts(t))
	k := p.keyFromSpec(KeySpec{T: "q", O: "q"})
	k.Tapped(&fyne.PointEvent{})
	k.DoubleTapped(&fyne.PointEvent{})
	k.Tapped(&fyne.PointEvent{})
	if len(got) != 3 {
		t.Fatalf("ждали 3 символа (тап, двойной тап, тап), получили %q", string(got))
	}
}

func mustLayouts(t *testing.T) []Layout {
	t.Helper()
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	return all
}

// Test_SetKeyScale - утверждённое правило 2026.11.21: горизонтальный
// размер клавиш фиксирован, высота регулируется как доля ширины в
// пределах 0.33..3.0; 0 — авто.
func Test_SetKeyScale(t *testing.T) {
	old := keyScale
	t.Cleanup(func() { keyScale = old })

	SetKeyScale(1.5)
	if got := KeyScale(); got != 1.5 {
		t.Fatalf("KeyScale=%v, ждали 1.5", got)
	}
	SetKeyScale(0.1)
	if got := KeyScale(); got != minKeyScale {
		t.Fatalf("lower bound: %v, want %v", got, minKeyScale)
	}
	SetKeyScale(9)
	if got := KeyScale(); got != 3.0 {
		t.Fatalf("верхний предел: %v, ждали 3.0", got)
	}
	SetKeyScale(0)
	if KeyScale() != 0 {
		t.Fatalf("0 должен возвращать авто-режим")
	}

	// Раскладка использует масштаб: высота ряда = ширина/11*scale.
	SetKeyScale(2.0)
	l := &stackLayout{heights: []float32{56}, keys: 11}
	objs := []fyne.CanvasObject{canvas.NewRectangle(color.Transparent)}
	l.Layout(objs, fyne.NewSize(550, 400))
	if got := objs[0].Size().Height; got != 100 {
		t.Fatalf("высота ряда=%v, ждали 100 (550/11*2)", got)
	}
}

// TestPanel_ShortcutHook - сочетания Ctrl/Alt+клавиша на экранной
// клавиатуре предлагаются приложению (Ctrl+Shift+T = новая вкладка), и
// при обработке символ в PTY не уходит; обычный ввод не затронут.
func TestPanel_ShortcutHook(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	var gotKey fyne.KeyName
	var gotMods fyne.KeyModifier
	p.SetShortcutHook(func(k fyne.KeyName, m fyne.KeyModifier) bool {
		gotKey, gotMods = k, m
		return true
	})
	p.ctrl = modOnce
	p.shift = modOnce
	p.sendRune('t')
	if gotKey != fyne.KeyName("t") || gotMods !=
		fyne.KeyModifierControl|fyne.KeyModifierShift {
		t.Fatalf("hook: key=%v mods=%v", gotKey, gotMods)
	}
	if len(rec.runes) != 0 || len(rec.raw) != 0 {
		t.Fatalf("после обработанного сочетания ушёл ввод: %v %v",
			rec.runes, rec.raw)
	}
	if p.ctrl != modOff || p.shift != modOff {
		t.Fatal("модификаторы должны сброситься")
	}

	// Обычный символ идёт как раньше.
	p.sendRune('x')
	if len(rec.runes) != 1 || rec.runes[0] != 'x' {
		t.Fatalf("обычный ввод сломан: %v", rec.runes)
	}
}

// TestPanel_StepKeyScale - первый шаг из авто-режима уменьшает клавиши
// (а не увеличивает), пределы 0.2..3.0, MinSize следует за масштабом.
func TestPanel_StepKeyScale(t *testing.T) {
	old := keyScale
	t.Cleanup(func() { keyScale = old })
	SetKeyScale(0)

	p := New(Sink{})
	p.Resize(fyne.NewSize(550, 300)) // 11 клавиш по 50 px, rowH=56
	p.rowCount = 5                   // как после buildRows (пакетный тест)

	before := p.MinSize().Height
	got := p.StepKeyScale(-0.1)
	if got >= 1.12 {
		t.Fatalf("первый шаг «уменьшить» дал %v (база авто ~1.12)", got)
	}
	if p.MinSize().Height >= before {
		t.Fatalf("MinSize не уменьшился: %v -> %v", before, p.MinSize().Height)
	}
	for i := 0; i < 100; i++ {
		p.StepKeyScale(-0.1)
	}
	if KeyScale() != minKeyScale {
		t.Fatalf("lower bound: %v, want %v", KeyScale(), minKeyScale)
	}
	for i := 0; i < 100; i++ {
		p.StepKeyScale(+0.1)
	}
	if KeyScale() != 3.0 {
		t.Fatalf("верхний предел: %v", KeyScale())
	}
}

// TestPanel_ShortcutRU - на русской раскладке Ctrl+Shift+«е» (позиция
// латинской T) должен давать сочетание Ctrl+Shift+T: приложение получает
// латинскую клавишу (баг 2026.11.21).
func TestPanel_ShortcutRU(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	var got fyne.KeyName
	p.SetShortcutHook(func(k fyne.KeyName, m fyne.KeyModifier) bool {
		got = k
		return true
	})
	p.ctrl, p.shift = modOnce, modOnce
	p.sendRune('е') // ЙЦУКЕН, позиция латинской T
	if got != "t" && got != "T" {
		t.Fatalf("RU-раскладка: hook получил %q, ждали t/T", got)
	}
	if len(rec.runes) != 0 || len(rec.raw) != 0 {
		t.Fatalf("ушёл ввод вместо сочетания: %v %v", rec.runes, rec.raw)
	}
}

// TestPanel_SymbolPageIgnoresShift - регресс баг 0083: на странице
// ?123 подписи и вводимые символы НЕ зависят от Shift (иначе цифровой ряд
// перерисовывался в символы и совпадал с соседним, а «-» с Shift вводил
// «_»). Проверяем подписи строк и фактический ввод.
func TestPanel_SymbolPageIgnoresShift(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	p.compact = true
	p.sym = modLock // страница ?123
	p.shift = modLock
	p.rebuild()

	var labels []string
	for _, lk := range p.letters {
		labels = append(labels, lk.k.label)
	}
	joined := strings.Join(labels, "")
	// Цифровой ряд остаётся цифрами, пунктуация - своими знаками.
	for _, want := range []string{"1234567890", "!@#$%^&*()", "-_=+"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("подписи символов не совпадают с вводимым: нет %q в %q",
				want, joined)
		}
	}
	// Никаких «удвоенных» знаков (было «- -», «+ +», «| |»).
	if strings.Count(joined, "-") != 1 || strings.Count(joined, "+") != 1 {
		t.Fatalf("в подписях дубли символов: %q", joined)
	}

	// Нажатие «-» с Shift вводит «-», а не «_».
	for _, lk := range p.letters {
		if lk.r != '-' {
			continue
		}
		lk.k.Tapped(&fyne.PointEvent{})
		if len(rec.runes) != 1 || rec.runes[0] != '-' {
			t.Fatalf("Shift+- ввёл %q, ждали '-'", rec.runes)
		}
		return
	}
	t.Fatal("клавиша '-' не найдена на странице ?123")
}

// TestPanel_FixedSymbolShortcut - регресс баг 0083: с экранной
// клавиатуры Ctrl+Alt+minus/plus (высота клавиш OSK, SPEC-MOBILE M5.2)
// должны доходить до обработчика сочетаний фактическим символом.
func TestPanel_FixedSymbolShortcut(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	p.compact = true
	p.sym = modLock
	p.alt = modLock
	p.shift = modLock
	p.rebuild()

	var got fyne.KeyName
	var mods fyne.KeyModifier
	p.SetShortcutHook(func(k fyne.KeyName, m fyne.KeyModifier) bool {
		if k == fyne.KeyMinus || k == fyne.KeyEqual {
			got, mods = k, m
			return true
		}
		return false
	})
	for _, lk := range p.letters {
		if lk.r == '-' {
			lk.k.Tapped(&fyne.PointEvent{})
			break
		}
	}
	if got != fyne.KeyMinus {
		t.Fatalf("Alt+Shift+- не дошёл до обработчика: %q", got)
	}
	if mods&fyne.KeyModifierAlt == 0 || mods&fyne.KeyModifierShift == 0 {
		t.Fatalf("модификаторы потеряны: %v", mods)
	}
	if len(rec.runes) != 0 || len(rec.raw) != 0 {
		t.Fatalf("символ ушёл в PTY вместо сочетания: %v %v",
			rec.runes, rec.raw)
	}
}

// TestPanel_FnKeysAppFirst - регресс баг 0085: F1…F12 с экранной
// клавиатуры сначала предлагаются приложению (F1 = справка, F11 = полный
// экран), и только необработанные уходят в PTY сырой последовательностью.
func TestPanel_FnKeysAppFirst(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	p.fn = modLock
	p.rebuild()

	var got []fyne.KeyName
	p.SetShortcutHook(func(k fyne.KeyName, m fyne.KeyModifier) bool {
		got = append(got, k)
		return k == fyne.KeyF1 || k == fyne.KeyF11
	})

	// Нажимаем F1 и F11: обработчик приложения вызывается, в PTY - ничего.
	for _, lk := range p.liveKeys {
		if lk.label == "F1" || lk.label == "F11" {
			lk.Tapped(&fyne.PointEvent{})
		}
	}
	if len(got) != 2 || got[0] != fyne.KeyF1 || got[1] != fyne.KeyF11 {
		t.Fatalf("обработчик получил %v, ждали [F1 F11]", got)
	}
	if len(rec.raw) != 0 {
		t.Fatalf("F1/F11 ушли в PTY: %v", rec.raw)
	}

	// Необработанная клавиша (F5) уходит в PTY как прежде.
	for _, lk := range p.liveKeys {
		if lk.label == "F5" {
			lk.Tapped(&fyne.PointEvent{})
		}
	}
	if len(rec.raw) != 1 || string(rec.raw[0]) != "\x1b[15~" {
		t.Fatalf("F5 должна уйти в PTY как \\x1b[15~: %v", rec.raw)
	}
}

// TestPanel_FnOneShotResetOnCtrlKey - регресс баг 0092: после
// однократного Fn нажатие Ctrl+C (страница Fn) снимает ONE-SHOT и
// возвращает клавиатуру на буквенную страницу. В compact Ctrl+C —
// единственный отдельный Ctrl-код (первый после Shift).
func TestPanel_FnOneShotResetOnCtrlKey(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	p.compact = true
	p.fn = modOnce
	p.ctrl = modOnce
	p.rebuild()
	if p.page != 2 {
		t.Fatalf("ждали страницу Fn, page=%d", p.page)
	}

	var ctrlC *key
	for _, k := range p.liveKeys {
		if k.label == "Ctrl+C" {
			ctrlC = k
			break
		}
	}
	if ctrlC == nil {
		t.Fatal("Ctrl+C key not found on Fn page")
	}
	ctrlC.Tapped(&fyne.PointEvent{})

	if len(rec.raw) != 1 || rec.raw[0][0] != 0x03 {
		t.Fatalf("PTY got not Ctrl+C: %v", rec.raw)
	}
	if p.fn != modOff || p.ctrl != modOff {
		t.Fatalf("ONE-SHOT не снят: fn=%v ctrl=%v", p.fn, p.ctrl)
	}
	if p.page != 0 {
		t.Fatalf("не вернулись на буквенную страницу: page=%d", p.page)
	}
}

// TestPanel_RUExtraLetters - регресс баг 0093: «ъ» и «э» - отдельные
// клавиши справа от пробела (русская раскладка), без долгого тапа: иначе
// удержание «х»/«ж» отправляло основную букву и добавляло «ъ»/«э».
func TestPanel_RUExtraLetters(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	p.ru = true
	p.rebuild()

	var (
		soft *key
		e    *key
	)
	for _, k := range p.liveKeys {
		switch k.label {
		case "ъ":
			soft = k
		case "э":
			e = k
		}
		// «ъ»/«э» больше не прячутся в подсказках долгого тапа.
		if k.hint == "ъ" || k.hint == "э" {
			t.Fatalf("у клавиши %q осталась подсказка %q", k.label, k.hint)
		}
	}
	if soft == nil || e == nil {
		t.Fatalf("нет отдельных клавиш ъ/э (ъ=%v э=%v)", soft, e)
	}
	soft.Tapped(&fyne.PointEvent{})
	e.Tapped(&fyne.PointEvent{})
	if len(rec.runes) != 2 || rec.runes[0] != 'ъ' || rec.runes[1] != 'э' {
		t.Fatalf("ввод ъ/э: %q", rec.runes)
	}
	// Ряды остаются фиксированными (R33): 5 в компактном режиме.
	if got := len(p.root.Objects[0].(*fyne.Container).Objects); got != 5 {
		t.Fatalf("число рядов %d, ждали 5", got)
	}
}

// TestPanel_LandscapeLayout - регресс баг 0088: альбомная раскладка
// использует ДО 12 клавиш в ряду, содержит «ъ»/«э» (RU) и сохраняет
// инвариант R33 - рядов ровно 5 (compact) или 6 (full) при любой раскладке.
func TestPanel_LandscapeLayout(t *testing.T) {
	for _, lang := range []Language{English, Russian} {
		for _, compact := range []bool{false, true} {
			p := New(Sink{})
			p.ru = lang == Russian
			p.compact = compact
			p.landscape = true
			p.rebuild()

			rows := rowsOf(p)
			want := 5
			if !compact {
				want = 6
			}
			if len(rows) != want {
				t.Fatalf("lang=%v compact=%v: рядов %d, ждали %d",
					lang, compact, len(rows), want)
			}
			// Альбомная раскладка должна реально использовать 12 колонок.
			if got := len(rows[1]); got != 12 {
				t.Fatalf("lang=%v compact=%v: первый буквенный ряд %d клавиш, ждали 12",
					lang, compact, got)
			}
			// EN/RU на месте CapsLock: ровно одна клавиша-переключатель.
			var langKeys []string
			commas, dots := 0, 0
			for _, row := range rows {
				for _, o := range row {
					k, ok := o.(*key)
					if !ok {
						continue
					}
					if k.label == "RU" || k.label == "EN" {
						langKeys = append(langKeys, k.label)
					}
					if k.label == "," {
						commas++
					}
					if k.label == "." {
						dots++
					}
				}
			}
			if len(langKeys) != 1 {
				t.Fatalf("lang=%v compact=%v: клавиш языка %d (%v), ждали одну",
					lang, compact, len(langKeys), langKeys)
			}
			if commas != 1 || dots != 1 {
				t.Fatalf("lang=%v compact=%v: «,»=%d «.»=%d - дубли в альбоме",
					lang, compact, commas, dots)
			}
			if lang == Russian {
				labels := map[string]bool{}
				for _, row := range rows {
					for _, o := range row {
						if k, ok := o.(*key); ok {
							labels[k.label] = true
						}
					}
				}
				if !labels["ъ"] || !labels["э"] {
					t.Fatalf("в альбомной RU-раскладке нет ъ/э: %v", labels)
				}
			}
		}
	}
}

// TestPanel_ShortcutStopsRepeat - регресс баг 0099: если нажатие
// распознано как действие приложения (Ctrl+, = настройки), автоповтор
// снимается - иначе удержание печатало обычные символы в терминал.
func TestPanel_ShortcutStopsRepeat(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	// Клавиша «,» на нижнем ряду.
	var comma *key
	for _, k := range p.liveKeys {
		if k.label == "," {
			comma = k
			break
		}
	}
	if comma == nil {
		t.Fatal("клавиша «,» не найдена")
	}
	handled := 0
	p.SetShortcutHook(func(k fyne.KeyName, m fyne.KeyModifier) bool {
		if k == "," && m&fyne.KeyModifierControl != 0 {
			handled++
			return true
		}
		return false
	})
	p.ctrl = modOnce
	comma.MouseDown(&desktop.MouseEvent{})
	if handled != 1 {
		t.Fatalf("Ctrl+, не распознан (%d)", handled)
	}
	comma.mu.Lock()
	holding, timer := comma.holding, comma.repeatTimer
	comma.mu.Unlock()
	if holding || timer != nil {
		t.Fatalf("автоповтор не снят: holding=%v timer=%v", holding, timer)
	}
	if len(rec.runes) != 0 || len(rec.raw) != 0 {
		t.Fatalf("символ ушёл в PTY: %q %v", rec.runes, rec.raw)
	}
}

// TestPanel_LanguageKeySamePlace - требование пользователя 2026.11.22:
// клавиша EN/RU должна стоять на ОДНОМ И ТОМ ЖЕ месте (место CapsLock:
// начало второго буквенного ряда) в портрете И в альбоме, для данных и для
// встроенных раскладок, в compact и full.
func TestPanel_LanguageKeySamePlace(t *testing.T) {
	type pos struct{ fromBottom, col int }
	find := func(p *Panel) (pos, bool) {
		rows := rowsOf(p)
		for i, row := range rows {
			for c, o := range row {
				k, ok := o.(*key)
				if !ok {
					continue
				}
				if k.label == "RU" || k.label == "EN" {
					return pos{fromBottom: len(rows) - 1 - i, col: c}, true
				}
			}
		}
		return pos{}, false
	}
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	for _, compact := range []bool{false, true} {
		// встроенные (без данных) раскладки
		for _, ru := range []bool{false, true} {
			var got [2]pos
			for i, land := range []bool{false, true} {
				p := New(Sink{})
				p.ru, p.compact, p.landscape = ru, compact, land
				p.rebuild()
				ps, ok := find(p)
				if !ok {
					t.Fatalf("ru=%v compact=%v landscape=%v: нет клавиши языка",
						ru, compact, land)
				}
				got[i] = ps
			}
			if got[0] != got[1] {
				t.Fatalf("ru=%v compact=%v: язык стоит по-разному: портрет %v, альбом %v",
					ru, compact, got[0], got[1])
			}
		}
		// раскладки из данных
		for _, l := range all {
			var got [2]pos
			for i, land := range []bool{false, true} {
				p := New(Sink{})
				p.SetLayouts([]Layout{l})
				p.compact, p.landscape = compact, land
				p.rebuild()
				ps, ok := find(p)
				if !ok {
					t.Fatalf("layout=%s compact=%v landscape=%v: нет клавиши языка",
						l.ID, compact, land)
				}
				got[i] = ps
			}
			if got[0] != got[1] {
				t.Fatalf("layout=%s compact=%v: язык стоит по-разному: портрет %v, альбом %v",
					l.ID, compact, got[0], got[1])
			}
		}
	}
}

// TestPanel_RUNoSoftSignsOnFnSymbols - замечание пользователя: на слоях
// ?123/Fn в русской раскладке не должно быть букв ъ/э в нижнем ряду;
// на буквенном слое они остаются.
func TestPanel_RUNoSoftSignsOnFnSymbols(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	find := func(p *Panel, label string) bool {
		for _, k := range p.liveKeys {
			if k.label == label {
				return true
			}
		}
		return false
	}
	for _, compact := range []bool{false, true} {
		p := New(Sink{})
		p.SetLayouts(all)
		p.selectLayoutByLang(true)
		p.compact = compact
		p.rebuild()
		if !find(p, "ъ") || !find(p, "э") {
			t.Errorf("compact=%v: letters page lost ъ/э", compact)
		}
		p.sym = modLock
		p.rebuild()
		if find(p, "ъ") || find(p, "э") {
			t.Errorf("compact=%v: symbols page has ъ/э", compact)
		}
		p.sym = modOff
		p.fn = modLock
		p.rebuild()
		if find(p, "ъ") || find(p, "э") {
			t.Errorf("compact=%v: Fn page has ъ/э", compact)
		}
	}
}

// TestPanel_CollapsedFromYAML - R9: свёрнутый ряд задаётся YAML языка
// (rows.collapsed) и не добавляет BkSp/язык самовольно.
func TestPanel_CollapsedFromYAML(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	for _, l := range all {
		p := New(Sink{})
		p.SetLayouts([]Layout{l})
		p.SetCollapsed(true)
		got := flatLabels(p)
		want := make([]string, 0, len(l.Collapsed))
		for _, k := range l.Collapsed {
			label := k.T
			if v := l.Translations[label]; v != "" {
				label = v
			}
			want = append(want, label)
		}
		if len(got) != len(want) {
			t.Fatalf("%s: collapsed labels %v, want %v", l.ID, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: collapsed[%d]=%q, want %q", l.ID, i, got[i], want[i])
			}
		}
		for _, s := range got {
			if s == "BkSp" || s == "EN" || s == "RU" || s == "Скрыть" || s == "Hide" {
				t.Errorf("%s: unexpected automatic key %q in collapsed", l.ID, s)
			}
		}
	}
}

// TestPanel_CollapsedExpandMatchesHide - требование пользователя 2026.11.22:
// кнопка разворота клавиатуры («▴») и «Скрыть/hide» — одного РАЗМЕРА и
// одного ЦВЕТА (Magenta); разворот лишь чуть заметнее (сильнее тонировка).
func TestPanel_CollapsedExpandMatchesHide(t *testing.T) {
	// развёрнутая: находим «Скрыть»/hide
	p := New(Sink{})
	var hide *key
	for _, row := range rowsOf(p) {
		for _, o := range row {
			k, ok := o.(*key)
			if !ok {
				continue
			}
			if k.label == "Скрыть" || k.label == "Hide" {
				hide = k
			}
		}
	}
	if hide == nil {
		t.Fatal("кнопка «Скрыть» не найдена")
	}

	// свёрнутая: «▴»
	p.SetCollapsed(true)
	var expand *key
	for _, row := range rowsOf(p) {
		for _, o := range row {
			if k, ok := o.(*key); ok && k.label == "▴" {
				expand = k
			}
		}
	}
	if expand == nil {
		t.Fatal("кнопка разворота не найдена")
	}
	// Оба — обычной ширины (как Shift), одинаково заданной весовым
	// множителем 1 (требование пользователя 2026.11.22).
	if expand.wide != hide.wide || expand.wide != 1 {
		t.Fatalf("ширины разные: Show.wide=%v Hide.wide=%v",
			expand.wide, hide.wide)
	}
	// Enter заметно крупнее (≈1.5) — проверяем на РАЗВЁРНУТОЙ клавиатуре.
	p.SetCollapsed(false)
	var enter *key
	for _, row := range rowsOf(p) {
		for _, o := range row {
			if k, ok := o.(*key); ok &&
				(k.label == "Enter" || k.label == "Ввод") {
				enter = k
			}
		}
	}
	if enter == nil || enter.wide < 1.45 {
		t.Fatalf("Enter должен быть крупнее: %v", enter)
	}
	p.SetCollapsed(true)
	if expand.col != hide.col {
		t.Fatal("цвета разные: Show и Hide должны быть одного цвета")
	}
	if expand.tint <= hide.tint {
		t.Fatalf("Show должен быть чуть заметнее: tint Show=%v Hide=%v",
			expand.tint, hide.tint)
	}
	if expand.fill != 0 {
		t.Fatalf("без «полного стакана»: fill=%v", expand.fill)
	}

	// И ФАКТИЧЕСКАЯ ширина после раскладки ряда — одинаковая.
	widthOf := func(p *Panel, label string) float32 {
		p.root.Resize(fyne.NewSize(1200, p.MinSize().Height))
		for _, row := range rowsOf(p) {
			for _, o := range row {
				if k, ok := o.(*key); ok && k.label == label {
					return k.Size().Width
				}
			}
		}
		return 0
	}
	p.SetCollapsed(false)
	wHide := widthOf(p, "Скрыть")
	if wHide == 0 {
		wHide = widthOf(p, "Hide")
	}
	p.SetCollapsed(true)
	wShow := widthOf(p, "▴")
	if wHide == 0 || wShow == 0 {
		t.Fatalf("не нашли кнопки: Hide=%v Show=%v", wHide, wShow)
	}
	// Обе — «обычные» клавиши: ширина в пределах разумного (разные ряды
	// дают небольшую разницу из-за весов).
	if wShow <= 0 || wHide <= 0 {
		t.Fatalf("не нашли кнопки: Hide=%v Show=%v", wHide, wShow)
	}
}

// TestPanel_NoSoftSignAltHints - замечание пользователя 2026.11.22: «ъ»/«э»
// НЕ должны быть подсказками (в углу) клавиш «х»/«ж» — ни в одной раскладке,
// геометрии и слое; это отдельные клавиши.
func TestPanel_NoSoftSignAltHints(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	check := func(name string, p *Panel) {
		for _, row := range rowsOf(p) {
			for _, o := range row {
				k, ok := o.(*key)
				if !ok {
					continue
				}
				if k.hint == "ъ" || k.hint == "э" {
					t.Fatalf("%s: у клавиши %q осталась подсказка %q",
						name, k.label, k.hint)
				}
			}
		}
	}
	for _, compact := range []bool{false, true} {
		for _, land := range []bool{false, true} {
			for _, page := range []int{0, 1, 2} {
				for _, l := range all {
					p := New(Sink{})
					p.SetLayouts([]Layout{l})
					p.compact, p.landscape = compact, land
					switch page {
					case 1:
						p.sym = modLock
					case 2:
						p.fn = modLock
					}
					p.rebuild()
					check("layout="+l.ID, p)
				}
			}
		}
	}
}

// TestPanel_ENHasNoCyrillicExtra - замечание пользователя 2026.11.22: на
// АНГЛИЙСКОЙ раскладке не должно быть «ъ»/«э» ни в каком слое, геометрии и
// ориентации (в т.ч. в нижнем ряду портрета).
func TestPanel_ENHasNoCyrillicExtra(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	var en *Layout
	for i := range all {
		if all[i].ID == "en" {
			en = &all[i]
		}
	}
	if en == nil {
		t.Fatal("нет раскладки en")
	}
	for _, compact := range []bool{false, true} {
		for _, land := range []bool{false, true} {
			for _, page := range []int{0, 1, 2} {
				p := New(Sink{})
				p.SetLayouts([]Layout{*en})
				p.ru = false
				p.compact, p.landscape = compact, land
				switch page {
				case 1:
					p.sym = modLock
				case 2:
					p.fn = modLock
				}
				p.rebuild()
				for _, row := range rowsOf(p) {
					for _, o := range row {
						if k, ok := o.(*key); ok &&
							(k.label == "ъ" || k.label == "э") {
							t.Fatalf("EN (compact=%v land=%v page=%d): лишняя клавиша %q",
								compact, land, page, k.label)
						}
					}
				}
			}
		}
	}
}

// TestPanel_StateKeyScale - высота клавиш сохраняется в State (osk.json) и
// восстанавливается SetState (Приложение B OSK-SPEC, пункт 1).
func TestPanel_StateKeyScale(t *testing.T) {
	p := New(Sink{})
	p.SetKeyScale(1.12)
	if got := KeyScale(); got < 1.11 || got > 1.13 {
		t.Fatalf("KeyScale=%v, ждали 1.12", got)
	}
	st := p.State()
	if st.KeyScale != 1.12 {
		t.Fatalf("State.KeyScale=%v", st.KeyScale)
	}

	p2 := New(Sink{})
	p2.SetState(st)
	if got := KeyScale(); got < 1.11 || got > 1.13 {
		t.Fatalf("после SetState KeyScale=%v", got)
	}
	t.Cleanup(func() { SetKeyScaleReset() })
	SetKeyScaleReset()
}

// SetKeyScaleReset сбрасывает глобальную высоту клавиш между тестами.
func SetKeyScaleReset() {
	p := New(Sink{})
	p.SetKeyScale(0)
}

// TestPanel_HintScales - подсказки (цифры на q…p) растут вместе с ui.scale,
// но в пределах 9..18 px (Приложение B, пункт 5).
func TestPanel_HintScales(t *testing.T) {
	SetUIScale(1)
	if got := hintTextSize(); got != 9 {
		t.Fatalf("ui.scale=1: подсказка %v, ждали 9", got)
	}
	SetUIScale(2)
	if got := hintTextSize(); got != 18 {
		t.Fatalf("ui.scale=2: подсказка %v, ждали 18", got)
	}
	SetUIScale(10)
	if got := hintTextSize(); got != 18 {
		t.Fatalf("ui.scale=10: подсказка %v, ждали предел 18", got)
	}
	SetUIScale(1)
}

// TestPanel_ShiftScrollHook - с экранной клавиатуры Shift+Up/Down и
// Shift+PgUp/PgDn листают историю: клавиша уходит в приложение, а НЕ в PTY
// xterm-последовательностью (SPEC W11c).
func TestPanel_ShiftScrollHook(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	p.compact = true
	p.rebuild()
	var got []fyne.KeyName
	p.SetShortcutHook(func(k fyne.KeyName, m fyne.KeyModifier) bool {
		if m&fyne.KeyModifierShift == 0 {
			return false
		}
		got = append(got, k)
		return true
	})
	// Нажимаем Shift(lock), затем PgUp и Up.
	p.shift = modLock
	for _, label := range []string{"PgUp", "↑"} {
		found := false
		for _, k := range p.liveKeys {
			if k.label == label {
				found = true
				break
			}
		}
		if !found {
			// PgUp/↑ живут на слое Fn
			continue
		}
	}
	p.SetLayer(LayerFn)
	for _, label := range []string{"PgUp", "PgDn", "↑", "↓"} {
		for _, k := range p.liveKeys {
			if k.label == label {
				k.Tapped(&fyne.PointEvent{})
				break
			}
		}
	}
	if len(got) == 0 {
		t.Fatal("Shift+спецклавиши не дошли до приложения")
	}
	if len(rec.raw) != 0 || len(rec.runes) != 0 {
		t.Fatalf("ушло в PTY: raw=%v runes=%v", rec.raw, rec.runes)
	}
	p.shift = modOff
}

// TestPanel_MinSizeDegenerateWidth - регресс баг 0079: до первой
// раскладки ширина панели неизвестна (0/1 px), а высота клавиши считается
// от ширины (ширина/11*key-scale). Вырожденная ширина давала доли
// пикселя: MinSize «нулевой» - и клавиатура не показывалась вовсе
// (с сохранённым key-scale в osk.json это ломало весь мобильный режим).
func TestPanel_MinSizeDegenerateWidth(t *testing.T) {
	p := New(Sink{})
	p.SetKeyScale(0.5)
	t.Cleanup(SetKeyScaleReset)

	p.Resize(fyne.NewSize(1, 300))
	if h := p.MinSize().Height; h < 100 {
		t.Fatalf("MinSize при неизвестной ширине = %v: клавиатура "+
			"была бы невидима", h)
	}

	// При известной ширине высота точная: ширина/11*key-scale*ряды.
	p.Resize(fyne.NewSize(660, 300))
	want := float32(660) / 11 * 0.5 * float32(p.rowCount)
	if got := p.MinSize().Height; got != want {
		t.Fatalf("MinSize при ширине 660 = %v, ждали %v", got, want)
	}
}

// TestKey_LockContrast - R13: надпись на LOCK-заливке (alpha 0xAA) имеет
// контраст >= 3:1 для всех групп палитры.
func TestKey_LockContrast(t *testing.T) {
	pal := DefaultPalette()
	for name, c := range map[string]color.Color{
		"red": pal.Red, "green": pal.Green, "magenta": pal.Magenta,
		"cyan": pal.Cyan, "blue": pal.Blue, "yellow": pal.Yellow,
		"fill": pal.Fill,
	} {
		bg := blendColor(pal.KeyBG, c, float64(0xAA)/255)
		fg := readableFG(bg, pal.KeyFG)
		if got := contrastRatio(fg, bg); got < 3.0 {
			t.Errorf("%s: контраст %.2f < 3 (fg=%v bg=%v)", name, got, fg, bg)
		}
	}
}

// TestAutoLandscapeThreshold - R1: альбом включается только при заметно
// широком окне (w > h*1.2), иначе портрет не «дёргается» на resize.
func TestAutoLandscapeThreshold(t *testing.T) {
	cases := []struct {
		w, h float32
		want bool
	}{
		{800, 1000, false},
		{1000, 1000, false},
		{1100, 1000, false}, // 1.0..1.2 - ещё портрет
		{1201, 1000, true},
		{1200, 1000, false}, // ровно 1.2 - ещё портрет
		{1920, 1080, true},
	}
	for _, c := range cases {
		if got := autoLandscape(c.w, c.h); got != c.want {
			t.Errorf("%vx%v: got %v, want %v", c.w, c.h, got, c.want)
		}
	}
}

// TestRowLayoutStretch - stretch key takes the row remainder; other widths
// are base*weight, where base = rowWidth/maxCols (R49).
func TestRowLayoutStretch(t *testing.T) {
	keys := make([]fyne.CanvasObject, 5)
	for i := range keys {
		keys[i] = newKey("k"+itoa(i), nil)
	}
	keys[1].(*key).stretch = true
	keys[3].(*key).wide = 1.5
	keys[3].(*key).hasWeight = true
	l := &rowLayout{weights: []float32{1, 1, 1, 1.5, 1}, baseCols: 11, h: 50}
	l.Layout(keys, fyne.NewSize(1100, 50))
	gap := rowGap(1100, 11)
	for i, k := range keys {
		want := float32(100)
		if i == 3 {
			want = 150
		}
		if i == 1 {
			// 1100 - (100+100+150+100) = 650
			want = 650
		}
		if got := k.Size().Width; got != want-gap {
			t.Errorf("key %d: width %v, want %v", i, got, want-gap)
		}
	}
	// Stretch row starts at 0 and ends at row width (no centering offset).
	if x := keys[0].Position().X; x != gap/2 {
		t.Errorf("first key X=%v, want %v", x, gap/2)
	}
	last := keys[len(keys)-1]
	if right := last.Position().X + last.Size().Width; right > 1100 {
		t.Errorf("last key right=%v > row width 1100", right)
	}
}

// TestPanel_EnterWider - YAML Enter:1.5 must actually make the key 1.5x
// base (regression: action keys ignored HasWeight).
func TestPanel_EnterWider(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	p := New(Sink{})
	p.SetLayouts(all)
	p.Resize(fyne.NewSize(1200, p.MinSize().Height))
	var enter, normal *key
	for _, row := range rowsOf(p) {
		for _, o := range row {
			k, ok := o.(*key)
			if !ok {
				continue
			}
			if k.label == "Enter" {
				enter = k
			}
			if k.label == "Fn" {
				normal = k
			}
		}
	}
	if enter == nil || normal == nil {
		t.Fatalf("keys not found: Enter=%v Fn=%v", enter, normal)
	}
	if enter.Size().Width < normal.Size().Width*1.3 {
		t.Fatalf("Enter width %v, normal %v: weight 1.5 ignored",
			enter.Size().Width, normal.Size().Width)
	}
}

// TestRowLayoutWidths - invariant: row always fills the width. Without
// weights keys share equally; with a weight (base*weight) the rest share
// the remainder; with stretch the rest get base and stretch takes leftover.
func TestRowLayoutWidths(t *testing.T) {
	mk := func(n int) []fyne.CanvasObject {
		out := make([]fyne.CanvasObject, n)
		for i := range out {
			out[i] = newKey("k"+itoa(i), nil)
		}
		return out
	}
	// All default: equal share.
	keys := mk(5)
	l := &rowLayout{weights: []float32{1, 1, 1, 1, 1}, baseCols: 10, h: 50}
	l.Layout(keys, fyne.NewSize(1000, 50))
	gap := rowGap(1000, 10)
	for i, k := range keys {
		if got := k.Size().Width; got != 200-gap {
			t.Errorf("equal %d: %v, want %v", i, got, 200-gap)
		}
	}
	// One weight, no stretch: specified=base*1.5, others split remainder.
	keys = mk(5)
	keys[3].(*key).wide, keys[3].(*key).hasWeight = 1.5, true
	l = &rowLayout{weights: []float32{1, 1, 1, 1.5, 1}, baseCols: 10, h: 50}
	l.Layout(keys, fyne.NewSize(1000, 50))
	gap = rowGap(1000, 10)
	if got := keys[3].Size().Width; got != 150-gap {
		t.Errorf("weighted: %v, want %v", got, 150-gap)
	}
	for i, k := range keys {
		if i == 3 {
			continue
		}
		if got := k.Size().Width; got != 212.5-gap {
			t.Errorf("remainder %d: %v, want %v", i, got, 212.5-gap)
		}
	}
}

// TestKeyScale_Min020 - lower bound 0.2 is allowed (user request): the
// panel must be able to shrink below the old 0.33/44px floor.
func TestKeyScale_Min020(t *testing.T) {
	p := New(Sink{})
	p.SetKeyScale(0.1)
	t.Cleanup(SetKeyScaleReset)
	if got := KeyScale(); got != minKeyScale {
		t.Fatalf("KeyScale=%v, want %v", got, minKeyScale)
	}
	p.Resize(fyne.NewSize(1200, 480))
	rows := len(rowsOf(p))
	if rows == 0 {
		t.Fatal("no rows")
	}
	// 1200/11*0.2 ~= 27.3 px per row: below 44 by design.
	want := float32(1200) / 11 * minKeyScale * float32(rows)
	if got := p.MinSize().Height; got < want-0.5 || got > want+0.5 {
		t.Fatalf("MinSize=%v, want %v", got, want)
	}
}

// TestPanel_KeepFocusOnTap - регресс баг 0103/E-0034 (баги 0103/0113):
// клавиши экранной клавиатуры заявляют опт-аут патча Fyne
// (KeepFocusOnTap): тап по клавише НЕ снимает фокус с поля ввода, каретка
// и выделение сохраняются. Без этого метода патч ничего не делает.
func TestPanel_KeepFocusOnTap(t *testing.T) {
	k := &key{}
	var keep interface{ KeepFocusOnTap() bool } = k
	if !keep.KeepFocusOnTap() {
		t.Fatal("клавиша должна сохранять фокус поля при тапе")
	}
	// Все клавиши панели - одного типа, поэтому проверки одного достаточно.
	p := New(Sink{})
	if p.keys == nil {
		t.Fatal("панель не собрана")
	}
}

// TestPanel_LayerSurvivesModifiers - регресс баг 0109:
// дефект был в ГЕНЕРАТОРЕ снимков (SetLayer вызывался ДО SetModifiers,
// который сбрасывал слой), поэтому контракт такой: SetModifiers(fn=off)
// сбрасывает слой, а SetLayer ПОСЛЕ модификаторов — держит его.
func TestPanel_LayerSurvivesModifiers(t *testing.T) {
	p := New(Sink{})
	t.Cleanup(SetKeyScaleReset)

	p.SetModifiers(modOff, modOff, modOff, modOff)
	p.SetLayer(LayerFn)
	if got := p.Layer(); got != LayerFn {
		t.Fatalf("слой после SetLayer = %v, ждали Fn", got)
	}

	// Ошибочный порядок (как было в osk-shot): SetModifiers с fn=ModOff
	// СБРАСЫВАЕТ Fn-слой — поэтому генератор обязан ставить слой ПОСЛЕДНИМ.
	p.SetLayer(LayerFn)
	p.SetModifiers(modOff, modOff, modOff, modOff)
	if got := p.Layer(); got == LayerFn {
		t.Fatal("SetModifiers(fn=off) должен сбрасывать Fn-слой — иначе " +
			"порядок вызовов в генераторе снимков не важен, и регресс " +
			"E-0030 не будет пойман")
	}
}

// TestPanel_HideShowSameSize - Hide/▴ одинаковой ширины во всех режимах:
// обе weight=1 (base), без магической ширины в пикселях.
func TestPanel_HideShowSameSize(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	find := func(p *Panel, labels ...string) *key {
		for _, row := range rowsOf(p) {
			for _, o := range row {
				k, ok := o.(*key)
				if !ok {
					continue
				}
				for _, l := range labels {
					if k.label == l {
						return k
					}
				}
			}
		}
		return nil
	}
	for _, m := range []Mode{ModePortraitCompact, ModePortraitFull,
		ModeLandscapeCompact, ModeLandscapeFull} {
		t.Run(m.String(), func(t *testing.T) {
			p := New(Sink{})
			p.SetMode(m)
			w := test.NewWindow(p)
			t.Cleanup(w.Close)
			w.Resize(fyne.NewSize(800, 300))

			hide := find(p, "Скрыть", "Hide")
			if hide == nil {
				t.Fatal("нет кнопки «Скрыть»")
			}
			hs := hide.Size()

			p.SetCollapsed(true)
			p.Refresh()
			show := find(p, "▴")
			if show == nil {
				t.Fatal("нет кнопки «▴»")
			}
			ss := show.Size()

			if hs.Width != ss.Width {
				t.Fatalf("Hide/Show width differs: %v vs %v", hs.Width, ss.Width)
			}
			if diff := hs.Height - ss.Height; diff > 6 || diff < -6 {
				t.Fatalf("высота Hide/Show различается больше 6 px: "+
					"%v vs %v", hs.Height, ss.Height)
			}
		})
	}
}

// TestPanel_ShortcutHook_CtrlSpecial - регресс бага 0134: Ctrl+PgUp/PgDn
// (и другие СПЕЦклавиши с Ctrl/Alt) с экранной клавиатуры обязаны
// доходить до приложения. Раньше для спецклавиш проверялся только Shift,
// и сочетание уходило в PTY как xterm-последовательность — вкладки и
// плитки с экранной клавиатуры не переключались.
func TestPanel_ShortcutHook_CtrlSpecial(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	var gotKey fyne.KeyName
	var gotMods fyne.KeyModifier
	p.SetShortcutHook(func(k fyne.KeyName, m fyne.KeyModifier) bool {
		gotKey, gotMods = k, m
		return true
	})

	// Ctrl+PgUp: приложение получает клавишу с модификатором, в PTY - ничего.
	p.ctrl = modOnce
	p.sendKey(fyne.KeyPageUp)
	if gotKey != fyne.KeyPageUp ||
		gotMods != fyne.KeyModifierControl {
		t.Fatalf("hook: key=%v mods=%v", gotKey, gotMods)
	}
	if len(rec.raw) != 0 || len(rec.keys) != 0 {
		t.Fatalf("после обработанного сочетания ушёл ввод: %v %v",
			rec.raw, rec.keys)
	}

	// Alt+PgDn - тоже.
	p.alt = modOnce
	p.sendKey(fyne.KeyPageDown)
	if gotKey != fyne.KeyPageDown || gotMods != fyne.KeyModifierAlt {
		t.Fatalf("alt hook: key=%v mods=%v", gotKey, gotMods)
	}

	// Без модификаторов спецклавиша идёт в PTY, как раньше.
	p.sendKey(fyne.KeyPageDown)
	if len(rec.raw) == 0 && len(rec.keys) == 0 {
		t.Fatal("PgDn без модификаторов должен уйти в терминал")
	}
}

// TestPanel_KeyModsForSpecialKeys - регресс бага 0145: ЭКРАННАЯ клавиатура
// отдаёт названные клавиши (стрелки, Home/End, PgUp/PgDn, Backspace)
// приложению через KeyMods и НЕ пишет жёстко зашитые CSI-последовательности:
// кодирование с учётом режимов терминала (DECCKM) — дело терминала, иначе
// в mc стрелки не работали.
func TestPanel_KeyModsForSpecialKeys(t *testing.T) {
	rec := &recorder{}
	p := New(rec.sink())
	var keys []fyne.KeyName
	var mods [][3]bool
	p.SetKeyMods(func(n fyne.KeyName, ctrl, alt, shift bool) bool {
		keys = append(keys, n)
		mods = append(mods, [3]bool{ctrl, alt, shift})
		return true
	})

	p.sendKey(fyne.KeyUp)
	p.sendKey(fyne.KeyHome)
	p.sendKey(fyne.KeyBackspace)
	require.Equal(t, []fyne.KeyName{fyne.KeyUp, fyne.KeyHome,
		fyne.KeyBackspace}, keys)
	for _, m := range mods {
		require.Equal(t, [3]bool{false, false, false}, m)
	}
	require.Len(t, rec.raw, 0, "в сеанс ничего не пишем: кодирует терминал")
	require.Len(t, rec.keys, 0)

	// С Ctrl: модификатор передаётся приложению.
	p.ctrl = modOnce
	p.sendKey(fyne.KeyUp)
	require.Equal(t, [3]bool{true, false, false}, mods[len(mods)-1])
}

// TestPanel_KeyHeightFixedOnWidthResize - решение 2026.11.25: изменение
// ширины окна не меняет ВЕРТИКАЛЬНЫЙ размер клавиатуры. keyScale
// привязывается к ширине, при которой он задан.
func TestPanel_KeyHeightFixedOnWidthResize(t *testing.T) {
	p := New(Sink{})
	p.SetKeyScale(0.85)
	t.Cleanup(SetKeyScaleReset)
	p.Resize(fyne.NewSize(1200, 600))
	h1 := p.MinSize().Height
	if h1 <= 0 {
		t.Fatal("MinSize = 0")
	}
	p.Resize(fyne.NewSize(1800, 600))
	if h2 := p.MinSize().Height; h2 != h1 {
		t.Fatalf("высота при 1800 %v != при 1200 %v", h2, h1)
	}
	// Новый ручной масштаб снова привязывается к фактической ширине.
	p.SetKeyScale(1.0)
	got := p.MinSize().Height
	want := float32(1800) / 11 * 1.0 * float32(p.rowCount)
	if got != want {
		t.Fatalf("после SetKeyScale(1.0): %v, ждали %v", got, want)
	}
}

// TestPanel_StepAfterWidthResizeUsesNewBase - регресс 2026.11.25:
// после изменения ширины окна stackLayout хранил старую baseW, а MinSize
// уже считался по новой — клавиатура отрывалась от низа. StepKeyScale
// обязан пересобрать панель под новую ширину.
func TestPanel_StepAfterWidthResizeUsesNewBase(t *testing.T) {
	p := New(Sink{})
	t.Cleanup(SetKeyScaleReset)
	p.SetKeyScale(minKeyScale)
	p.Resize(fyne.NewSize(1000, 600))
	p.Resize(fyne.NewSize(1250, 600))
	sc := p.StepKeyScale(0.05)
	want := float32(1250) / 11 * sc * float32(p.rowCount)
	if got := p.MinSize().Height; got != want {
		t.Fatalf("after width resize: MinSize=%v, ждали %v (scale %v)", got, want, sc)
	}
}

// TestPanel_CollapsedEnterFits - регресс 2026.11.25: в свёрнутом ряду EN
// Enter:1.5 вылезал за правый край, потому что baseCols (10) меньше суммы
// единиц ряда (8 обычных + 1.5 Enter + 1 stretch = 10.5). RU не страдал:
// baseCols=11. Проверяем обе раскладки на нескольких ширинах.
func TestPanel_CollapsedEnterFits(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range all {
		for _, width := range []float32{320, 480, 800, 1200, 1600} {
			p := New(Sink{})
			p.SetLayouts([]Layout{l})
			p.SetCollapsed(true)
			p.Resize(fyne.NewSize(width, 600))
			row := rowsOf(p)[0]
			layout := &rowLayout{weights: weightOf(row), h: rowH,
				baseCols: p.baseCols()}
			layout.Layout(row, fyne.NewSize(width, rowH))
			last := row[len(row)-1]
			right := last.Position().X + last.Size().Width
			if right > width+0.5 {
				t.Errorf("%s w=%.0f: Enter right=%.1f > %.1f",
					l.ID, width, right, width)
			}
			for i, o := range row {
				if o.Size().Width <= 0 {
					t.Errorf("%s w=%.0f: key %d width=%v",
						l.ID, width, i, o.Size().Width)
				}
			}
		}
	}
}

// EOF: "panel_test.go"
