// File: "registry_test.go"

package fyneterm

import (
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Registry_Defaults - встроенные действия: подписи, категории и
// привязки по умолчанию (SPEC U1-U2, единый реестр действий).
func Test_Registry_Defaults(t *testing.T) {
	reg := NewRegistry()
	for _, a := range DefaultActions() {
		reg.Add(a)
	}
	require.Equal(t, len(DefaultActions()), len(reg.All()))
	for _, a := range reg.All() {
		require.True(t, a.Label != "", "действие %q без подписи", a.ID)
		require.True(t, a.Category != "", "действие %q без категории", a.ID)
		require.True(t, len(a.Bindings) > 0,
			"действие %q без привязки по умолчанию", a.ID)
	}
	// Привязки в реестре и в структуре Keybindings совпадают: умолчания
	// объявлены один раз (DefaultActions).
	kb := DefaultKeybindings()
	require.Equal(t, kb.Copy, reg.Get(ActionCopy).Bindings)
	require.Equal(t, kb.FullScreen, reg.Get(ActionFullScreen).Bindings)
	require.Equal(t, kb.OpacityDown, reg.Get(ActionOpacityDown).Bindings)
	require.Equal(t, 0, len(reg.Conflicts()),
		"умолчания не должны конфликтовать")
}

// Test_Registry_Dispatch - сочетание находит действие и вызывает его;
// отключённое (пустые привязки) - не вызывает.
func Test_Registry_Dispatch(t *testing.T) {
	reg := NewRegistry()
	for _, a := range DefaultActions() {
		reg.Add(a)
	}
	var mu sync.Mutex
	var got []ActionID
	spy := func(id ActionID) func() {
		return func() {
			mu.Lock()
			got = append(got, id)
			mu.Unlock()
		}
	}
	reg.Get(ActionCopy).Handler = spy(ActionCopy)
	reg.Get(ActionZoomIn).Handler = spy(ActionZoomIn)

	require.True(t, reg.Dispatch(fyne.KeyC,
		Modifiers{Ctrl: true, Shift: true}))
	require.True(t, reg.Dispatch(fyne.KeyEqual, Modifiers{Ctrl: true}))
	require.False(t, reg.Dispatch(fyne.KeyC, Modifiers{Ctrl: true}),
		"Ctrl+C не привязан: он должен уходить программе")

	mu.Lock()
	require.Equal(t, []ActionID{ActionCopy, ActionZoomIn}, got)
	mu.Unlock()

	// Пустой список привязок отключает действие.
	require.NoError(t, reg.SetBindings(ActionCopy, nil))
	require.False(t, reg.Dispatch(fyne.KeyC,
		Modifiers{Ctrl: true, Shift: true}))
}

// Test_Registry_AppAction - приложение добавляет свои действия (вкладки,
// настройки) в тот же реестр, и они срабатывают из виджета (SPEC U0/U3).
func Test_Registry_AppAction(t *testing.T) {
	var called int
	reg := NewRegistry()
	reg.Add(&Action{
		ID:       ActionID("tab-new"),
		Label:    "New Tab",
		Category: CategoryTab,
		Defaults: mustBind(t, "Ctrl+Shift+T"),
		Bindings: mustBind(t, "Ctrl+Shift+T"),
		Handler:  func() { called++ },
	})
	w, _ := newTestTerminal(t, 20, 5, Config{Actions: reg})
	require.Equal(t, reg, w.Actions(),
		"приложение получает свой реестр действий")

	sc := desktopShortcut(fyne.KeyT,
		fyne.KeyModifierControl|fyne.KeyModifierShift)
	w.TypedShortcut(&sc)
	require.Equal(t, 1, called, "действие приложения должно сработать")
}

// Test_Registry_DispatchSuper - сочетание с Super находит действие
// (Alt+стрелки при этом остаются программе, решение 16.19).
func Test_Registry_DispatchSuper(t *testing.T) {
	reg := NewRegistry()
	called := 0
	reg.Add(&Action{
		ID: "layout-focus-left", Label: "Focus Pane Left",
		Category: CategoryLayout, Bindings: mustBind(t, "Super+Left"),
		Handler: func() { called++ },
	})

	sc := desktopShortcut(fyne.KeyLeft, fyne.KeyModifierSuper)
	require.True(t, reg.DispatchShortcut(&sc))
	require.Equal(t, 1, called)
	require.False(t, reg.Dispatch(fyne.KeyLeft, Modifiers{Alt: true}),
		"Alt+Left не должен совпадать с Super+Left")
	require.False(t, reg.Dispatch(fyne.KeyLeft, Modifiers{}))
}

// Test_Registry_Enabled - недоступное действие не выполняется, но
// сочетание всё равно поглощается (не уходит программе).
func Test_Registry_Enabled(t *testing.T) {
	reg := NewRegistry()
	reg.Add(&Action{
		ID:       "tab-close",
		Label:    "Close Tab",
		Category: CategoryTab,
		Bindings: mustBind(t, "Ctrl+Shift+W"),
		Handler:  func() { t.Error("недоступное действие не должно вызываться") },
		Enabled:  func() bool { return false },
	})
	require.False(t, reg.Enabled("tab-close"))
	require.False(t, reg.Invoke("tab-close"))
	require.True(t, reg.Dispatch(fyne.KeyW,
		Modifiers{Ctrl: true, Shift: true}),
		"сочетание поглощается, даже если действие недоступно")
	require.False(t, reg.Invoke("no-such-action"),
		"неизвестное действие не выполняется")
}

// Test_Registry_Conflicts - одно сочетание на два действия (редактор
// клавиш не даёт такое сохранить, SPEC U2 п.7).
func Test_Registry_Conflicts(t *testing.T) {
	reg := NewRegistry()
	reg.Add(&Action{ID: "a", Label: "A", Bindings: mustBind(t, "Ctrl+Shift+X")})
	reg.Add(&Action{ID: "b", Label: "B", Bindings: mustBind(t, "Ctrl+Shift+X")})
	reg.Add(&Action{ID: "c", Label: "C", Bindings: mustBind(t, "Ctrl+Shift+Y")})
	got := reg.Conflicts()
	require.Equal(t, 1, len(got))
	require.Equal(t, "Ctrl+Shift+X", got[0].Binding.String())
	require.Equal(t, 2, len(got[0].Actions))
}

// Test_Registry_ApplyBindings - привязки из конфигурации: неизвестное
// действие - ошибка (fail-closed), сброс возвращает умолчания.
func Test_Registry_ApplyBindings(t *testing.T) {
	reg := NewRegistry()
	for _, a := range DefaultActions() {
		reg.Add(a)
	}
	err := reg.ApplyBindings(map[ActionID][]Binding{
		ActionID("no-such-action"): mustBind(t, "Ctrl+Q"),
	})
	require.ErrorIs(t, err, ErrBadBinding)

	require.NoError(t, reg.ApplyBindings(map[ActionID][]Binding{
		ActionCopy: mustBind(t, "Ctrl+Insert"),
	}))
	require.Equal(t, "Ctrl+Insert", reg.Get(ActionCopy).Bindings[0].String())

	reg.ResetBindings()
	require.Equal(t, DefaultKeybindings().Copy, reg.Get(ActionCopy).Bindings)
}

// mustBind разбирает список сочетаний (тестовая утилита).
func mustBind(t *testing.T, list ...string) []Binding {
	t.Helper()
	out, err := ParseBindings(list)
	require.NoError(t, err)
	return out
}

// desktopShortcut создаёт сочетание Fyne для тестов.
func desktopShortcut(key fyne.KeyName, mod fyne.KeyModifier) desktop.CustomShortcut {
	return desktop.CustomShortcut{KeyName: key, Modifier: mod}
}

// EOF: "registry_test.go"
