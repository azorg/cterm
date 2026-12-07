// File: "tabbar_theme_test.go"

package fyneterm

import (
	"image/color"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// Test_TabBarTheme_Scrollbar - регресс: полоса прокрутки панели вкладок
// тоньше стандартной и полупрозрачная, фон полосы не рисуется, а всё
// остальное берётся из темы приложения (замечание пользователя 2026.11.20:
// полоса закрывала сами вкладки).
func Test_TabBarTheme_Scrollbar(t *testing.T) {
	var th tabBarTheme

	require.Equal(t, float32(TabBarScrollbarSize),
		th.Size(theme.SizeNameScrollBar), "толщина полосы")
	require.Equal(t, float32(TabBarScrollbarSize),
		th.Size(theme.SizeNameScrollBarSmall))
	require.True(t, TabBarScrollbarSize < 8,
		"полоса должна быть тоньше стандартных 8 px")

	bar := th.Color(theme.ColorNameScrollBar, theme.VariantDark)
	_, _, _, a := bar.RGBA()
	require.True(t, a > 0 && a < 0xffff,
		"полоса видна, но не непрозрачна (альфа %d)", a)

	bg := th.Color(theme.ColorNameScrollBarBackground, theme.VariantDark)
	_, _, _, bgA := bg.RGBA()
	require.Equal(t, uint32(0), bgA, "фон полосы прозрачный")

	// Остальные размеры - из темы приложения, а не подменены.
	require.Equal(t, theme.DarkTheme().Size(theme.SizeNamePadding),
		th.Size(theme.SizeNamePadding))
	_, _, _, bgA = th.Color(theme.ColorNameBackground,
		theme.VariantDark).RGBA()
	_, _, _, wantA := theme.DarkTheme().Color(theme.ColorNameBackground,
		theme.VariantDark).RGBA()
	require.Equal(t, wantA, bgA, "прочие цвета - из темы приложения")
	require.Equal(t, color.Transparent, bg)
}

// Test_TabBarPad_ReservesScrollbar - регресс бага 0027: полоса прокрутки
// Fyne рисуется ПОВЕРХ содержимого, поэтому под ней должен быть пустой
// резерв: иначе она накрывает нижнюю 1 px рамку плашек, и линия обводки
// заголовков вкладок пропадает (у кнопок вне прокрутки она остаётся).
func Test_TabBarPad_ReservesScrollbar(t *testing.T) {
	row := container.NewGridWrap(fyne.NewSize(120, 24),
		canvas.NewRectangle(color.Transparent))
	l := tabBarPad{pad: TabBarScrollbarWide}

	min := l.MinSize([]fyne.CanvasObject{row})
	require.Equal(t, float32(120), min.Width)
	require.Equal(t, float32(24)+TabBarScrollbarWide, min.Height,
		"высота = ряд + резерв под полосу")

	// Резерв остаётся СНИЗУ: ряд не растягивается под полосу.
	l.Layout([]fyne.CanvasObject{row}, fyne.NewSize(120, 32))
	require.Equal(t, float32(24), row.Size().Height,
		"ряд заканчивается над полосой")
	require.Equal(t, float32(0), row.Position().Y)
}

// Test_TabBarScroll_PadMatchesStyle - регресс бага 0027: резерв под
// полосу равен её ДЕЙСТВУЮЩЕЙ толщине (тонкая 4 px, широкая 8 px), а не
// всегда 4 px - иначе широкая полоса снова накрывает рамку плашек.
func Test_TabBarScroll_PadMatchesStyle(t *testing.T) {
	row := container.NewGridWrap(fyne.NewSize(120, 24),
		canvas.NewRectangle(color.Transparent))
	bar := newTabBarScroll(row)
	for _, c := range []struct {
		name string
		st   tabBarStyle
	}{
		{"few tabs", tabBarStyleFor(false, 2)},
		{"many tabs", tabBarStyleFor(false, TabBarScrollbarAfter+2)},
		{"compact few", tabBarStyleFor(true, 2)},
		{"compact many", tabBarStyleFor(true, TabBarScrollbarAfter+2)},
	} {
		t.Run(c.name, func(t *testing.T) {
			bar.setPad(c.st.scrollbarSize())
			require.Equal(t, float32(24)+c.st.scrollbarSize(),
				bar.MinSize().Height,
				"резерв совпадает с толщиной полосы")
		})
	}
}

// Test_TabBarTheme_LabelSize - регресс баг 0122: кегль подписи вкладки
// берётся из стиля панели (приложение передаёт шрифт терминала), а
// компактный режим его НЕ уменьшает - подпись должна читаться как текст
// терминала.
func Test_TabBarTheme_LabelSize(t *testing.T) {
	base := currentTheme().Size(theme.SizeNameText)

	// Кегль 0 - из темы приложения (обычное поведение по умолчанию).
	require.Equal(t, base, newTabBarTheme(tabBarStyle{}).Size(theme.SizeNameText))

	// Заданный кегль отдаётся как есть (включая компактный режим).
	th := newTabBarTheme(tabBarStyle{LabelSize: 21,
		PadScale: CompactPadScale, IconScale: CompactIconScale})
	require.Equal(t, float32(21), th.Size(theme.SizeNameText),
		"кегль подписи из стиля панели")

	// Компакт без заданного кегля - тот же размер, что в теме.
	compact := tabBarStyleFor(true, 2)
	require.Equal(t, float32(0), compact.LabelSize)
	require.Equal(t, base,
		newTabBarTheme(compact).Size(theme.SizeNameText),
		"компакт не уменьшает кегль подписи")
}

// EOF: "tabbar_theme_test.go"
