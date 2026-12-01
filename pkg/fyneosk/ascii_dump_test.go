// File: "ascii_dump_test.go"

package fyneosk

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// Test_DumpASCII печатает ASCII-схемы ВСЕХ раскладок для OSK-SPEC:
// 4 геометрии x 2 языка x 3 слоя + Shift-варианты букв + свёрнутый вид.
//
// Запуск: OSKDUMP=1 go test -run Test_DumpASCII -v ./pkg/fyneosk/
func Test_DumpASCII(t *testing.T) {
	if os.Getenv("OSKDUMP") != "1" {
		t.Skip("OSKDUMP!=1")
	}
	out, err := dumpASCII()
	if err != nil {
		t.Fatal(err)
	}
	fmt.Print(out)
}

// dumpASCII возвращает все 34 схемы (для OSKDUMP и golden-теста).
func dumpASCII() (string, error) {
	app := test.NewApp()
	defer app.Quit()

	// Схемы — из ПРОДАКШН-пути: раскладки из layouts/*.yaml, как в cterm.
	all, err := LoadLayouts()
	if err != nil {
		return "", fmt.Errorf("LoadLayouts: %w", err)
	}
	// Golden-схемы ОС-независимы: берём ВСЕ раскладки, а не выбранные по
	// локали (SelectLayouts("") на LANG=C не включает русскую, и дамп
	// расходился с Приложением A - CI падал, локально проходил).
	chosen := all
	var b strings.Builder

	geoName := map[string]string{
		"portrait-full":     "P-F (портрет, полная)",
		"portrait-compact":  "P-C (портрет, компакт)",
		"landscape-full":    "L-F (альбом, полная)",
		"landscape-compact": "L-C (альбом, компакт)",
	}
	layerName := map[int]string{0: "БУКВЫ", 1: "?123 (СИМВОЛЫ)", 2: "FN (F-КЛАВИШИ)"}
	langName := map[bool]string{false: "EN (английская)", true: "RU (русская)"}

	dump := func(title string, p *Panel) {
		rows := rowsOf(p)
		fmt.Fprintf(&b, "### %s — %d рядов, колонок %d..%d\n", title, len(rows),
			minCols(rows), maxCols(rows))
		printRowsASCIITo(&b, rows)
		b.WriteString("\n")
	}

	for _, ru := range []bool{false, true} {
		for _, geo := range []string{"portrait-full", "portrait-compact",
			"landscape-full", "landscape-compact"} {
			land := geo[:1] == "l"
			compact := geo[len(geo)-7:] == "compact"
			for page := 0; page <= 2; page++ {
				p := New(Sink{})
				p.SetLayouts(chosen)
				// Язык задаётся ТЕКУЩЕЙ раскладкой (R39), а не полем ru:
				// rebuild() синхронизирует ru с layouts[cur].id, поэтому
				// без выбора раскладки все «RU»-схемы печатались как EN.
				p.selectLayoutByLang(ru)
				p.landscape, p.compact = land, compact
				switch page {
				case 1:
					p.sym = modLock
				case 2:
					p.fn = modLock
				}
				p.rebuild()
				dump(fmt.Sprintf("%s / %s / %s", geoName[geo], langName[ru],
					layerName[page]), p)
			}
			// Shift (LOCK) для буквенного слоя: подписи становятся заглавными.
			p := New(Sink{})
			p.SetLayouts(chosen)
			p.selectLayoutByLang(ru)
			p.landscape, p.compact = land, compact
			p.shift = modLock
			p.rebuild()
			dump(fmt.Sprintf("%s / %s / БУКВЫ + SHIFT (LOCK)",
				geoName[geo], langName[ru]), p)
		}
	}
	// свёрнутый вид — для обоих языков (отличается подписью пробела)
	for _, ru := range []bool{false, true} {
		p := New(Sink{})
		p.SetLayouts(chosen)
		p.selectLayoutByLang(ru)
		p.SetCollapsed(true)
		dump(fmt.Sprintf("collapsed (1 ряд) / %s", langName[ru]), p)
	}
	return b.String(), nil
}

// minCols/maxCols — число клавиш в самом узком/широком ряду (для шапки).
func minCols(rows [][]fyne.CanvasObject) int {
	m := 1 << 30
	for _, r := range rows {
		if len(r) < m {
			m = len(r)
		}
	}
	if m == 1<<30 {
		return 0
	}
	return m
}

func maxCols(rows [][]fyne.CanvasObject) int {
	m := 0
	for _, r := range rows {
		if len(r) > m {
			m = len(r)
		}
	}
	return m
}

// printRowsASCII печатает ряды таблицей; клавиша-Backspace (иконка без
// подписи) показывается как BkSp.
func printRowsASCII(rows [][]fyne.CanvasObject) {
	printRowsASCIITo(os.Stdout, rows)
}

func printRowsASCIITo(w io.Writer, rows [][]fyne.CanvasObject) {
	labels := make([][]string, len(rows))
	width := 0
	for i, row := range rows {
		for _, o := range row {
			l := "..."
			if k, ok := o.(*key); ok {
				l = k.label
				if l == "" && k.icon == "backspace" {
					l = "BkSp"
				}
				if l == "" {
					l = "(icon)"
				}
			}
			labels[i] = append(labels[i], l)
			if len(l) > width {
				width = len(l)
			}
		}
	}
	if width < 4 {
		width = 4
	}
	for _, row := range labels {
		line := "|"
		for _, l := range row {
			line += fmt.Sprintf(" %-*s |", width, l)
		}
		fmt.Fprintln(w, line)
	}
}

// Test_AppendixA_MatchesDump - golden: Приложение A OSK-SPEC совпадает с
// Test_DumpASCII (34 блока). Ловит ручные правки схем.
func Test_AppendixA_MatchesDump(t *testing.T) {
	got, err := dumpASCII()
	if err != nil {
		t.Fatal(err)
	}
	spec, err := os.ReadFile("OSK-SPEC.txt")
	if err != nil {
		t.Fatalf("OSK-SPEC.txt: %v", err)
	}
	s := string(spec)
	a := strings.Index(s, "ПРИЛОЖЕНИЕ A.")
	b := strings.Index(s, "ПРИЛОЖЕНИЕ B.")
	if a < 0 || b < 0 || b <= a {
		t.Fatal("в OSK-SPEC нет Приложения A/B")
	}
	part := s[a:b]
	i := strings.Index(part, "### ")
	if i < 0 {
		t.Fatal("в Приложении A нет схем")
	}
	want := strings.TrimSpace(part[i:])
	if want != strings.TrimSpace(got) {
		// Показываем первое расхождение.
		wa, ga := strings.Split(want, "\n"), strings.Split(strings.TrimSpace(got), "\n")
		for n := 0; n < len(wa) && n < len(ga); n++ {
			if wa[n] != ga[n] {
				t.Fatalf("Приложение A расходится со схемами (строка %d):\n spec: %q\n code: %q",
					n+1, wa[n], ga[n])
			}
		}
		t.Fatalf("Приложение A: %d строк, схемы: %d", len(wa), len(ga))
	}
}

// EOF: "ascii_dump_test.go"
