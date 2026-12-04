// File: "desktop_win_style.go"

package fyneterm

// Значения WallpaperStyle Windows (совпадают с пунктами «Положение
// изображения» в параметрах экрана). Файл без build-тега: перевод
// значения в стиль раскладки - чистая логика, и она проверяется тестами
// на любой платформе.
const (
	winStyleCenter  = "0"
	winStyleTile    = "1"
	winStyleStretch = "2"
	winStyleFit     = "6"
	winStyleFill    = "10"
	winStyleSpan    = "22"
)

// winStyleFromValue переводит значение WallpaperStyle в стиль раскладки.
//
// Span (22) - одна картинка на все мониторы: по геометрии это
// растяжение на общую область, поэтому DesktopStretched.
func winStyleFromValue(value string) (DesktopStyle, bool) {
	switch value {
	case winStyleCenter:
		return DesktopCentered, true
	case winStyleTile:
		return DesktopTiled, true
	case winStyleStretch, winStyleSpan:
		return DesktopStretched, true
	case winStyleFit:
		return DesktopScaled, true
	case winStyleFill:
		return DesktopZoomed, true
	}
	return DesktopZoomed, false
}

// EOF: "desktop_win_style.go"
