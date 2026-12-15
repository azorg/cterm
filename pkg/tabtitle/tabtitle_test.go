// File: "tabtitle_test.go"

package tabtitle

import (
	"errors"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_TabTitle_Parse - разбор режима: пусто = auto, регистр/пробелы не
// важны, неизвестное значение отвергается (конфигурация с опечаткой не
// должна «молча» превращаться в номер).
// spec: U3
func Test_TabTitle_Parse(t *testing.T) {
	cases := []struct {
		in   string
		want Mode
	}{
		{"", Auto},
		{"auto", Auto},
		{" Auto ", Auto},
		{"osc", OSC},
		{"OSC", OSC},
		{"program", Program},
		{"cwd", Cwd},
		{"number", Number},
	}
	for _, c := range cases {
		got, err := Parse(c.in)
		require.NoError(t, err, "Parse(%q)", c.in)
		require.Equal(t, c.want, got, "Parse(%q)", c.in)
	}

	for _, bad := range []string{"tab", "title", "process", "1"} {
		_, err := Parse(bad)
		require.Error(t, err, "Parse(%q) должен падать", bad)
		require.True(t, errors.Is(err, ErrBadMode),
			"Parse(%q): ошибка %v, ожидался ErrBadMode", bad, err)
	}
}

// Test_TabTitle_ModeList - список допустимых значений для настроек/справки
// содержит каждый режим ровно один раз.
// spec: U3
func Test_TabTitle_ModeList(t *testing.T) {
	list := ModeList()
	for _, m := range Modes {
		require.Contains(t, list, string(m))
	}
	require.Equal(t, "auto|osc|program|cwd|number", list)
}

// Test_TabTitle_ResolveAuto - режим auto: приоритет OSC > программа >
// каталог > номер.
// spec: U3
func Test_TabTitle_ResolveAuto(t *testing.T) {
	full := Parts{OSC: "vim file.go", Program: "vim",
		Dir: "/home/user/legacy-project", Default: "Tab 2", Number: 2}
	require.Equal(t, "vim file.go", Resolve(Auto, full, false),
		"OSC важнее программы и каталога")

	noOSC := Parts{Program: "htop", Dir: "/home/user/legacy-project",
		Default: "Tab 2", Number: 2}
	require.Equal(t, "htop", Resolve(Auto, noOSC, false),
		"без OSC подпись - имя foreground-процесса")

	noProc := Parts{Dir: "/home/user/legacy-project",
		Default: "Tab 2", Number: 2}
	require.Equal(t, "legacy-project", Resolve(Auto, noProc, false),
		"без программы подпись - имя рабочего каталога")

	empty := Parts{Default: "Tab 2", Number: 2}
	require.Equal(t, "Tab 2", Resolve(Auto, empty, false),
		"ничего не известно - номер вкладки")
}

// Test_TabTitle_ResolveFixed - фиксированные режимы берут ОДИН источник и
// не подменяют его другими (на планшете подпись не «прыгает»).
// spec: U3
func Test_TabTitle_ResolveFixed(t *testing.T) {
	p := Parts{OSC: "π -legacy-project", Program: "htop",
		Dir: "/home/user/legacy-project", Default: "Tab 2", Number: 2}

	require.Equal(t, "π -legacy-project", Resolve(OSC, p, false))
	require.Equal(t, "htop", Resolve(Program, p, false))
	require.Equal(t, "legacy-project", Resolve(Cwd, p, false))
	require.Equal(t, "Tab 2", Resolve(Number, p, false),
		"режим number игнорирует источники")

	// В фиксированном режиме остальные источники не используются: нет
	// своего - берётся номер вкладки.
	onlyDir := Parts{Dir: "/etc", Default: "Tab 5", Number: 5}
	require.Equal(t, "Tab 5", Resolve(Program, onlyDir, false),
		"program: процесса нет - номер, а не каталог")
	onlyOSC := Parts{OSC: "mc", Default: "Tab 5", Number: 5}
	require.Equal(t, "Tab 5", Resolve(Cwd, onlyOSC, false),
		"cwd: каталога нет - номер, а не OSC")
}

// Test_TabTitle_ResolveManual - переименование пользователем важнее
// любого режима и не теряется при смене источника; номер остаётся
// префиксом ручного заголовка (SPEC U3, решение 16.18).
// spec: U3
func Test_TabTitle_ResolveManual(t *testing.T) {
	p := Parts{Manual: "сборка", OSC: "vim", Program: "vim",
		Dir: "/home/user/legacy-project", Default: "Tab 1", Number: 1}
	for _, m := range Modes {
		require.Equal(t, "сборка", Resolve(m, p, false), "режим %s", m)
		require.Equal(t, "1 · сборка", Resolve(m, p, true),
			"режим %s: номер не теряется при переименовании", m)
	}

	// Номер неизвестен - ручной заголовок без префикса.
	noNumber := Parts{Manual: "сборка"}
	require.Equal(t, "сборка", Resolve(Auto, noNumber, true))
}

// Test_TabTitle_ResolveNumberPrefix - префикс номера («2 · htop»)
// добавляется к содержательной подписи, но не к самому номеру.
// spec: U3
func Test_TabTitle_ResolveNumberPrefix(t *testing.T) {
	p := Parts{Program: "htop", Default: "Tab 3", Number: 3}
	require.Equal(t, "3 · htop", Resolve(Auto, p, true))

	// Номер вкладки - уже «3»; второй раз его не приписываем.
	numberOnly := Parts{Default: "Tab 3", Number: 3}
	require.Equal(t, "Tab 3", Resolve(Auto, numberOnly, true))
	require.Equal(t, "Tab 3", Resolve(Number, numberOnly, true),
		"режим number: «Tab N» без второго номера")

	// Номер неизвестен - префикса нет.
	noNumber := Parts{Program: "htop"}
	require.Equal(t, "htop", Resolve(Auto, noNumber, true))
}

// Test_TabTitle_ResolveEmpty - пустая подпись допустима только у плиток
// (там номер рисуется отдельно, SPEC U9); Default пуст - пусто.
// spec: U3
func Test_TabTitle_ResolveEmpty(t *testing.T) {
	require.Equal(t, "", Resolve(Auto, Parts{}, false))
	require.Equal(t, "", Resolve(Cwd, Parts{Program: "htop"}, false),
		"cwd: подписи нет - пусто, программу не подставляем")
}

// Test_TabTitle_BaseName - имя каталога для подписи: хвостовые слэши,
// корень и домашний каталог не превращаются в пустую строку.
// spec: U3
func Test_TabTitle_BaseName(t *testing.T) {
	cases := map[string]string{
		"":                          "",
		"/":                         "/",
		"~":                         "~",
		"/home/user":                "user",
		"/home/user/":               "user",
		"/home/user/clear/":         "clear",
		"relative":                  "relative",
		"/home/user/legacy-project": "legacy-project",
	}
	for in, want := range cases {
		require.Equal(t, want, BaseName(in), "BaseName(%q)", in)
	}
}

// EOF: "tabtitle_test.go"
