// File: "layout_test.go"

package fyneosk

import (
	"strings"
	"testing"
)

// TestParseToken — человекочитаемый YAML-токен → KeySpec.
func TestParseToken(t *testing.T) {
	cases := []struct {
		tok   string
		fixed bool
		want  KeySpec
	}{
		{"q", false, KeySpec{T: "q", O: "q"}},
		{"q", true, KeySpec{T: "q", O: "q", Fixed: true}},
		{"1/!", false, KeySpec{T: "1", S: "!", O: "1"}},
		{"{", true, KeySpec{T: "{", O: "{", Fixed: true}},
		{"}", true, KeySpec{T: "}", O: "}", Fixed: true}},
		{"^C", true, KeySpec{T: "Ctrl+C", Act: "raw", Code: 0x03}},
		{"^c", true, KeySpec{T: "Ctrl+C", Act: "raw", Code: 0x03}},
		{"^\\", true, KeySpec{T: "Ctrl+\\", Act: "raw", Code: 0x1c}},
		{"{F12}", true, KeySpec{T: "F12", Act: "fkey", N: 12}},
		{"{Space:3.2}", false, KeySpec{T: "Space", Act: "space", W: 3.2, HasWeight: true}},
		{"Space:stretch", false, KeySpec{T: "Space", Act: "space", Stretch: true}},
		{"space:STRETCH", false, KeySpec{T: "Space", Act: "space", Stretch: true}},
		{"Enter:1.5", false, KeySpec{T: "Enter", Act: "enter", W: 1.5, HasWeight: true}},
		{"{BkSp}", true, KeySpec{T: "", Act: "backspace", Icon: "backspace"}},
		{"Скрыть", false, KeySpec{T: "Hide", Act: "hide"}},
		{"Ввод", false, KeySpec{T: "Enter", Act: "enter"}},
		{"Пробел:stretch", false, KeySpec{T: "Space", Act: "space", Stretch: true}},
		{"←", true, KeySpec{T: "←", Act: "left"}},
	}
	for _, c := range cases {
		got, err := parseToken(c.tok, c.fixed)
		if err != nil {
			t.Errorf("%q: %v", c.tok, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q: got %+v, want %+v", c.tok, got, c.want)
		}
	}
	if _, err := parseToken("{NoSuchKey}", true); err == nil {
		t.Fatal("unknown braced token must fail")
	}
	if _, err := parseToken("NoSuchKey", true); err == nil {
		t.Fatal("unknown word token must fail")
	}
}

// TestParseRowsWhitespace — количество пробелов/табов незначаще; пустые
// строки и комментарии вне блоков пропускаются.
func TestParseRowsWhitespace(t *testing.T) {
	row, err := parseRows("  q   w\te   r ", false)
	if err != nil {
		t.Fatalf("parseRows: %v", err)
	}
	if len(row) != 4 || row[0].T != "q" || row[3].T != "r" {
		t.Fatalf("row=%+v", row)
	}
	rows, err := parseRowBlock("q w\n\n e r \n", false)
	if err != nil {
		t.Fatalf("parseRowBlock: %v", err)
	}
	if len(rows) != 2 || len(rows[1]) != 2 {
		t.Fatalf("rows=%v", rows)
	}
}

// TestLoadLayoutsYAML — встроенные YAML-раскладки: независимые en/ru,
// все блоки заполнены, локали/priority читаются.
func TestLoadLayoutsYAML(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("layouts=%d, ждали en/ru", len(all))
	}
	byID := map[string]Layout{}
	for _, l := range all {
		byID[l.ID] = l
		if len(l.Top) == 0 || len(l.Collapsed) == 0 {
			t.Errorf("%s: нет top/collapsed", l.ID)
		}
		for _, vn := range viewNames {
			v, ok := l.Views[vn]
			if !ok || len(v.Letters) == 0 || len(v.Symbols) == 0 || len(v.Fn) == 0 {
				t.Errorf("%s/%s: не все блоки заполнены", l.ID, vn)
				continue
			}
			want := 5 // full: 4 содержательных + нижний
			if strings.HasSuffix(vn, "-compact") {
				want = 4
			}
			for name, rows := range map[string][][]KeySpec{
				"letters": v.Letters, "symbols": v.Symbols, "fn": v.Fn,
			} {
				if len(rows) != want {
					t.Errorf("%s/%s.%s: %d рядов, ждали %d",
						l.ID, vn, name, len(rows), want)
				}
			}
		}
	}
	if byID["ru"].Priority <= byID["en"].Priority {
		t.Errorf("ru priority=%d, en=%d", byID["ru"].Priority, byID["en"].Priority)
	}
	if ids := LocaleLayoutIDs("ru_RU.UTF-8"); len(ids) < 2 || ids[0] != "ru" {
		t.Errorf("ru_RU → %v", ids)
	}
	for _, loc := range []string{"C", "C.UTF-8", "POSIX", "uk", "uk_UA", "de"} {
		if ids := LocaleLayoutIDs(loc); len(ids) != 1 || ids[0] != "en" {
			t.Errorf("%s → %v, ждали [en]", loc, ids)
		}
	}
}

// TestLayoutViews_LastRowOwn — rows.top общий и НЕ дублируется во view;
// последний ряд каждого блока — содержательный нижний ряд раскладки.
func TestLayoutViews_LastRowOwn(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	for _, l := range all {
		top := keyLabels(l.Top)
		for _, vn := range viewNames {
			v := l.Views[vn]
			for name, rows := range map[string][][]KeySpec{
				"letters": v.Letters, "symbols": v.Symbols, "fn": v.Fn,
			} {
				if len(rows) < 2 {
					t.Errorf("%s/%s.%s: %d рядов", l.ID, vn, name, len(rows))
					continue
				}
				if got := keyLabels(rows[0]); got == top {
					t.Errorf("%s/%s.%s: верхний ряд продублирован во view",
						l.ID, vn, name)
				}
				last := rows[len(rows)-1]
				if !rowsHave([][]KeySpec{last}, "Space") ||
					(!rowsHave([][]KeySpec{last}, "Enter") &&
						!rowsHave([][]KeySpec{last}, "Ввод")) {
					t.Errorf("%s/%s.%s: в нижнем ряду нет Space/Enter",
						l.ID, vn, name)
				}
			}
		}
		// Нижний ряд ?123 — ответственность раскладки: в портрете он
		// отличается от буквенного (EN: - =, RU: э ъ).
		pf := l.Views["portrait-full"]
		if keyLabels(pf.Letters[len(pf.Letters)-1]) ==
			keyLabels(pf.Symbols[len(pf.Symbols)-1]) {
			t.Errorf("%s: нижние ряды букв и ?123 совпали", l.ID)
		}
	}
}

func keyLabels(row []KeySpec) string {
	labels := make([]string, 0, len(row))
	for _, k := range row {
		labels = append(labels, k.T)
	}
	return strings.Join(labels, " ")
}

// TestLayouts_CanonicalNamedKeys — в rows только английские канонические
// имена; переводы живут в translations и применяются при отображении.
func TestLayouts_CanonicalNamedKeys(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	check := func(l Layout, where string, row []KeySpec) {
		for _, k := range row {
			switch k.Act {
			case "space":
				if k.T != "Space" {
					t.Errorf("%s/%s: space T=%q", l.ID, where, k.T)
				}
			case "hide":
				if k.T != "Hide" {
					t.Errorf("%s/%s: hide T=%q", l.ID, where, k.T)
				}
			case "enter":
				if k.T != "Enter" {
					t.Errorf("%s/%s: enter T=%q", l.ID, where, k.T)
				}
			}
		}
	}
	for _, l := range all {
		check(l, "top", l.Top)
		check(l, "collapsed", l.Collapsed)
		for _, vn := range viewNames {
			v := l.Views[vn]
			for _, rows := range [][][]KeySpec{v.Letters, v.Symbols, v.Fn} {
				for _, row := range rows {
					check(l, vn, row)
				}
			}
		}
	}
	ru := all[0]
	for _, l := range all {
		if l.ID == "ru" {
			ru = l
		}
	}
	for name, want := range map[string]string{
		"Space": "Пробел", "Hide": "Скрыть", "Enter": "Ввод",
	} {
		if got := ru.Translations[name]; got != want {
			t.Errorf("ru translations[%q]=%q, want %q", name, got, want)
		}
	}
}

// TestKeys_ASCIIReachable - каждый печатный ASCII (EN) и вся не-буквенная
// пунктуация/цифры (RU) достижимы в каждой геометрии с учётом Shift.
func TestKeys_ASCIIReachable(t *testing.T) {
	all, err := LoadLayouts()
	if err != nil {
		t.Fatalf("LoadLayouts: %v", err)
	}
	var en Layout
	for _, l := range all {
		if l.ID == "en" {
			en = l
		}
	}
	for _, l := range all {
		for _, land := range []bool{false, true} {
			for _, compact := range []bool{false, true} {
				got := reachableRunes(l, land, compact)
				// EN доступна всегда (языковая клавиша): для не-EN проверяем
				// общий набор клавиатуры, а не отдельный язык.
				if l.ID != "en" {
					for r := range reachableRunes(en, land, compact) {
						got[r] = true
					}
				}
				for r := rune(0x20); r <= 0x7e; r++ {
					if l.ID != "en" && (r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
						continue
					}
					if !got[r] {
						t.Errorf("%s land=%v compact=%v: no %q", l.ID, land, compact, r)
					}
				}
			}
		}
	}
}

func reachableRunes(l Layout, land, compact bool) map[rune]bool {
	out := map[rune]bool{}
	addRows := func(rows [][]KeySpec) {
		for _, row := range rows {
			for _, k := range row {
				if k.Act == "space" {
					out[' '] = true
				}
				for _, s := range []string{k.O, k.S, k.T} {
					rs := []rune(s)
					if len(rs) == 1 {
						out[rs[0]] = true
						if !k.Fixed && k.Act == "" {
							out[shiftRune(rs[0])] = true
						}
					}
				}
			}
		}
	}
	addRows([][]KeySpec{l.Top})
	name := "portrait-full"
	switch {
	case land && compact:
		name = "landscape-compact"
	case land:
		name = "landscape-full"
	case compact:
		name = "portrait-compact"
	}
	v := l.Views[name]
	addRows(v.Letters)
	addRows(v.Symbols)
	addRows(v.Fn)
	return out
}

// EOF: "layout_test.go"
