// File: "primary_x11_linux_test.go"

//go:build linux

package fyneterm

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/azorg/cterm/pkg/testify/require"
)

// requireX11 пропускает тест, если нет живого X-сервера.
func requireX11(t *testing.T) {
	t.Helper()
	if os.Getenv("DISPLAY") == "" {
		t.Skip("нет DISPLAY")
	}
	if err := primaryOwner.connect(); err != nil {
		t.Skipf("нет X-сервера: %v", err)
	}
}

// Test_PrimaryX11_RoundTrip - регресс «PRIMARY требует xclip»
// (SPEC L3): свой X11-слой кладёт текст во владение выделением и сам же
// его читает - без внешних утилит. Проверяется и пустое/повторное
// значение.
func Test_PrimaryX11_RoundTrip(t *testing.T) {
	requireX11(t)

	const text = "PRIMARY without xclip: привет"
	require.True(t, primaryX11Set(text), "стали владельцем PRIMARY")
	got, ok := primaryX11Get()
	require.True(t, ok, "прочитали PRIMARY")
	require.Equal(t, text, got)

	// Замена текста: владелец тот же, данные новые (без перезапуска
	// событийного цикла).
	require.True(t, primaryX11Set("second"))
	got, ok = primaryX11Get()
	require.True(t, ok)
	require.Equal(t, "second", got)

	// Пустая строка не копируется (как и раньше): выделение не трогаем.
	setPrimary("   ")
	got, ok = primaryX11Get()
	require.True(t, ok)
	require.Equal(t, "second", got, "пробельная строка не затирает PRIMARY")
}

// Test_PrimaryX11_RepeatSet - повторные копирования не запускают второй
// событийный цикл (два цикла на одном соединении Xlib конкурировали бы за
// XNextEvent): после серии setPrimary текст читается, паники/гонки нет.
func Test_PrimaryX11_RepeatSet(t *testing.T) {
	requireX11(t)
	for i := 0; i < 20; i++ {
		require.True(t, primaryX11Set("text-"+string(rune('a'+i%26))))
	}
	got, ok := primaryX11Get()
	require.True(t, ok)
	require.Equal(t, "text-t", got, "последнее значение")
}

// Test_PrimaryX11_NoXclip - текст, положенный своим слоем, виден
// СТОРОННЕМУ клиенту (если в системе есть xclip - проверяем им). Это
// доказывает, что мы отвечаем по протоколу, а не только сами себе.
func Test_PrimaryX11_NoXclip(t *testing.T) {
	requireX11(t)
	path, err := exec.LookPath("xclip")
	if err != nil {
		t.Skip("xclip не установлен")
	}
	const text = "checked by xclip"
	require.True(t, primaryX11Set(text))

	out, err := exec.Command(path, "-selection", "primary", "-o").
		Output()
	require.NoError(t, err, "xclip прочитал PRIMARY")
	require.Equal(t, text, string(out))
}

// Test_PrimaryX11_NoDisplay - без X-сервера свой слой не паникует, а
// отдаёт false: вызывающий уходит на внешние утилиты.
func Test_PrimaryX11_NoDisplay(t *testing.T) {
	t.Setenv("DISPLAY", "")
	// Отдельные экземпляры: у общего соединения уже мог произойти
	// connect() в других тестах (sync.Once).
	owner := &primaryX11{}
	reader := &primaryX11{}
	require.False(t, owner.setPrimary("x"), "без DISPLAY владельцем не стать")
	if _, ok := reader.getPrimary(50 * time.Millisecond); ok {
		t.Fatal("без DISPLAY читать нечего")
	}
}

// Test_PrimaryX11_Timeout - чтение НЕ блокирует интерфейс: даже если
// владелец не отвечает, getPrimary возвращается в пределах таймаута
// (вставка средней кнопкой не должна зависать).
func Test_PrimaryX11_Timeout(t *testing.T) {
	requireX11(t)
	start := time.Now()
	_, _ = primaryReader.getPrimary(20 * time.Millisecond)
	elapsed := time.Since(start)
	require.True(t, elapsed < 2*time.Second,
		"чтение вернулось за %v (таймаут соблюдён)", elapsed)
}

// EOF: "primary_x11_linux_test.go"
