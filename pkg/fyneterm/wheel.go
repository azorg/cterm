// File: "wheel.go"

package fyneterm

import "math"

// WheelLines переводит дельту колеса мыши dy (единицы fyne.ScrollEvent) в
// число строк прокрутки: один щелчок (WheelNotch единиц) - WheelScrollLines
// строк, как в xfce4-terminal/VTE.
//
// *acc - накопитель дробного остатка (состояние жеста, не самого виджета):
// плавное колесо и тачпад присылают дельты меньше щелчка, и без накопления
// такие события либо терялись бы, либо (при принудительном минимуме в одну
// строку) листали бы БЫСТРЕЕ обычного колеса. Смена направления начинает
// счёт заново - иначе первый обратный щелчок тратился бы на погашение
// остатка, и вид «залипал».
func WheelLines(dy float64, acc *float64) int {
	if acc == nil || dy == 0 || math.IsNaN(dy) || math.IsInf(dy, 0) {
		return 0
	}
	if (*acc > 0 && dy < 0) || (*acc < 0 && dy > 0) {
		*acc = 0
	}
	*acc += dy * WheelScrollLines / WheelNotch
	// Округление к нулю с допуском: сумма дробных дельт
	// (0.6 + 0.6 + ... ) не должна терять строку из-за
	// погрешности float64.
	lines := int(*acc + math.Copysign(wheelAccEps, *acc))
	if lines == 0 {
		return 0
	}
	*acc -= float64(lines)
	if math.Abs(*acc) < wheelAccEps {
		*acc = 0 // накопитель очищен, чтобы остаток не «тянулся» вечно
	}
	return lines
}

// EOF: "wheel.go"
