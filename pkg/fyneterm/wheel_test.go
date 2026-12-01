// File: "wheel_test.go"

package fyneterm

import (
	"testing"

	"fyne.io/fyne/v2"
	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_WheelLines_Units - один щелчок колеса (WheelNotch единиц Fyne) даёт
// ровно WheelScrollLines строк, доли щелчка копятся (баг 0215: одно деление
// колеса улетало на 75 строк истории).
func Test_WheelLines_Units(t *testing.T) {
	cases := []struct {
		name string
		dy   float64
		want int
	}{
		{"щелчок вверх", WheelNotch, WheelScrollLines},
		{"щелчок вниз", -WheelNotch, -WheelScrollLines},
		{"два щелчка", 2 * WheelNotch, 2 * WheelScrollLines},
		{"ноль", 0, 0},
		{"доля щелчка", WheelNotch / 5, 0},
	}
	for _, c := range cases {
		acc := 0.0
		require.Equal(t, c.want, WheelLines(c.dy, &acc), c.name)
	}

	// NaN/Inf и nil-накопитель не двигают историю и не паникуют.
	var acc float64
	require.Equal(t, 0, WheelLines(0, nil))
	require.Equal(t, 0, WheelLines(0, &acc))
}

// Test_WheelLines_Accumulator - плавное колесо/тачпад: дробные дельты
// складываются, пока не составят целую строку, и не теряются.
func Test_WheelLines_Accumulator(t *testing.T) {
	var acc float64
	total := 0
	// Пять событий по 1/5 щелчка = один щелчок = WheelScrollLines строк.
	for i := 0; i < 5; i++ {
		total += WheelLines(WheelNotch/5, &acc)
	}
	require.Equal(t, WheelScrollLines, total,
		"пять дробных событий = один щелчок: %d строк", total)
	require.Equal(t, 0.0, acc, "остатка после целого щелчка нет")
}

// Test_WheelLines_DirectionReset - обратный щелчок не тратится на погашение
// остатка предыдущего направления (иначе вид «залипает»).
func Test_WheelLines_DirectionReset(t *testing.T) {
	var acc float64
	require.Equal(t, 2, WheelLines(WheelNotch/5*4, &acc), "остаток 0.4 щелчка")
	require.Equal(t, -WheelScrollLines, WheelLines(-WheelNotch, &acc),
		"обратный щелчок начинается заново")
}

// Test_Terminal_WheelScrollThreeLinesPerNotch - колесо на обычном экране
// листает историю ровно на WheelScrollLines строк за щелчок (паритет с
// xfce4-terminal/VTE), а не на «дельту Fyne, умноженную на три».
func Test_Terminal_WheelScrollThreeLinesPerNotch(t *testing.T) {
	w, sess := newTestTerminal(t, 80, 5, DefaultConfig())
	feedHistory(t, w, sess, 100)
	require.Equal(t, 0, w.ScrollOffset())

	for i := 1; i <= 3; i++ {
		w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
		require.Equal(t, i*WheelScrollLines, w.ScrollOffset(),
			"щелчок %d: смещение %d строк", i, i*WheelScrollLines)
	}

	// Вниз - тем же шагом, до самого низа истории.
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(-WheelNotch))})
	require.Equal(t, 2*WheelScrollLines, w.ScrollOffset())
}

// Test_Terminal_WheelScrollSmoothDelta - мелкие дельты (тачпад) не дают
// «прыжка» на строку за событие и суммарно дают тот же шаг, что колесо.
func Test_Terminal_WheelScrollSmoothDelta(t *testing.T) {
	w, sess := newTestTerminal(t, 80, 5, DefaultConfig())
	feedHistory(t, w, sess, 100)

	// События по 1/10 щелчка (плавное колесо/тачпад): смещение растёт
	// целыми строками по мере накопления доли щелчка, без «прыжков» на
	// строку за каждое событие.
	step := float32(WheelNotch / 10)
	for i := 1; i <= 10; i++ {
		w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, step)})
		require.Equal(t, i*WheelScrollLines/10, w.ScrollOffset(),
			"событие %d: строки копятся из долей щелчка", i)
	}
	require.Equal(t, WheelScrollLines, w.ScrollOffset(),
		"целый щелчок - %d строк", WheelScrollLines)
}

// Test_Terminal_WheelReportedToProgram - при отчёте мыши колесо уходит
// программе кнопками 64/65 и историю терминала не двигает (SPEC I7).
func Test_Terminal_WheelReportedToProgram(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MouseReporting = true
	w, sess := newTestTerminal(t, 80, 5, cfg)
	feedHistory(t, w, sess, 100)
	enableMouseMode(t, w, "1002")
	sess.reset()

	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(WheelNotch))})
	written := string(sess.Written())
	require.Contains(t, written, "[<64;", "колесо вверх - кнопка 64: %q", written)
	require.Equal(t, 0, w.ScrollOffset(), "история терминала не двигается")
}

// Test_Terminal_WheelNoHistory - колесо на экране без истории ничего не
// ломает и не паникует (fail-closed): нулевая и отрицательная дельты.
func Test_Terminal_WheelNoHistory(t *testing.T) {
	w, _ := newTestTerminal(t, 20, 5, DefaultConfig())
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, float32(-WheelNotch))})
	require.Equal(t, 0, w.ScrollOffset())
	w.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, 0)})
	require.Equal(t, 0, w.ScrollOffset())
}

// EOF: "wheel_test.go"
