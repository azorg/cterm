// File: "box.go"

package fyneterm

import (
	"image"
	"image/color"
	"image/draw"
)

// Отрисовка псевдографики СВОИМИ линиями (SPEC W2).
//
// Зачем: рамки mc/vim/tmux рисуются символами U+2500..U+257F. Глиф
// шрифта-заглушки (CJK, Nerd Font) не совпадает с сеткой, а глиф
// основного начертания растрируется в кэш-маску и при дробной высоте
// клетки не покрывает бант ceil(cellH) - на стыке строк остаётся 1-px
// шов (баг 0120). Поэтому кадр рисует поддерживаемую псевдографику сама:
// заливкой/линиями от края ФАКТИЧЕСКОГО пиксельного прямоугольника
// клетки до края - щели невозможны по построению, и от шрифта ничего не
// зависит. drawText оставляет векторный путь и для прямых вызовов, когда
// у основного начертания символа нет.

// Стили штриха в таблице boxArms.
const (
	boxNone   uint8 = iota
	boxLight        // тонкая линия
	boxHeavy        // толстая
	boxDouble       // двойная
)

// boxArms - «плечи» каждого символа: [вверх, вниз, влево, вправо].
//
// Покрыт весь употребительный набор: одинарные и двойные рамки, их
// комбинации, скруглённые углы и диагонали. Редкие варианты (штриховые,
// «половинные» линии U+2574..U+257F) остаются на шрифт.
var boxArms = map[rune][4]uint8{
	// Одинарные.
	'─': {boxNone, boxNone, boxLight, boxLight},
	'│': {boxLight, boxLight, boxNone, boxNone},
	'┌': {boxNone, boxLight, boxNone, boxLight},
	'┐': {boxNone, boxLight, boxLight, boxNone},
	'└': {boxLight, boxNone, boxNone, boxLight},
	'┘': {boxLight, boxNone, boxLight, boxNone},
	'├': {boxLight, boxLight, boxNone, boxLight},
	'┤': {boxLight, boxLight, boxLight, boxNone},
	'┬': {boxNone, boxLight, boxLight, boxLight},
	'┴': {boxLight, boxNone, boxLight, boxLight},
	'┼': {boxLight, boxLight, boxLight, boxLight},
	// Толстые.
	'━': {boxNone, boxNone, boxHeavy, boxHeavy},
	'┃': {boxHeavy, boxHeavy, boxNone, boxNone},
	'┏': {boxNone, boxHeavy, boxNone, boxHeavy},
	'┓': {boxNone, boxHeavy, boxHeavy, boxNone},
	'┗': {boxHeavy, boxNone, boxNone, boxHeavy},
	'┛': {boxHeavy, boxNone, boxHeavy, boxNone},
	'┣': {boxHeavy, boxHeavy, boxNone, boxHeavy},
	'┫': {boxHeavy, boxHeavy, boxHeavy, boxNone},
	'┳': {boxNone, boxHeavy, boxHeavy, boxHeavy},
	'┻': {boxHeavy, boxNone, boxHeavy, boxHeavy},
	'╋': {boxHeavy, boxHeavy, boxHeavy, boxHeavy},
	// Двойные.
	'═': {boxNone, boxNone, boxDouble, boxDouble},
	'║': {boxDouble, boxDouble, boxNone, boxNone},
	'╔': {boxNone, boxDouble, boxNone, boxDouble},
	'╗': {boxNone, boxDouble, boxDouble, boxNone},
	'╚': {boxDouble, boxNone, boxNone, boxDouble},
	'╝': {boxDouble, boxNone, boxDouble, boxNone},
	'╠': {boxDouble, boxDouble, boxNone, boxDouble},
	'╣': {boxDouble, boxDouble, boxDouble, boxNone},
	'╦': {boxNone, boxDouble, boxDouble, boxDouble},
	'╩': {boxDouble, boxNone, boxDouble, boxDouble},
	'╬': {boxDouble, boxDouble, boxDouble, boxDouble},
	// Смешанные одинарно-двойные (частые в TUI).
	'╒': {boxNone, boxLight, boxNone, boxDouble},
	'╓': {boxNone, boxDouble, boxNone, boxLight},
	'╕': {boxNone, boxLight, boxDouble, boxNone},
	'╖': {boxNone, boxDouble, boxLight, boxNone},
	'╘': {boxLight, boxNone, boxNone, boxDouble},
	'╙': {boxDouble, boxNone, boxNone, boxLight},
	'╛': {boxLight, boxNone, boxDouble, boxNone},
	'╜': {boxDouble, boxNone, boxLight, boxNone},
	'╞': {boxLight, boxLight, boxNone, boxDouble},
	'╟': {boxDouble, boxDouble, boxNone, boxLight},
	'╡': {boxLight, boxLight, boxDouble, boxNone},
	'╢': {boxDouble, boxDouble, boxLight, boxNone},
	'╤': {boxNone, boxLight, boxDouble, boxDouble},
	'╥': {boxNone, boxDouble, boxLight, boxLight},
	'╧': {boxLight, boxNone, boxDouble, boxDouble},
	'╨': {boxDouble, boxNone, boxLight, boxLight},
	'╪': {boxLight, boxLight, boxLight, boxDouble},
	'╫': {boxLight, boxLight, boxDouble, boxLight},
	// Скруглённые углы: рисуем прямыми (скругление - косметика, шов
	// важнее; в шрифте их обычно нет, и заглушка ломала рамку).
	'╭': {boxNone, boxLight, boxNone, boxLight},
	'╮': {boxNone, boxLight, boxLight, boxNone},
	'╯': {boxLight, boxNone, boxLight, boxNone},
	'╰': {boxLight, boxNone, boxNone, boxLight},
	// Диагонали.
	'╱': {},
	'╲': {},
	'╳': {},
}

// boxBlock - блоки и оттенки (U+2580..U+259F): рисуются заливкой.
var boxBlock = map[rune]func(r image.Rectangle) []image.Rectangle{
	'█': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{r} },
	'▀': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{upperPart(r, 2, 1)}
	},
	'▄': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{lowerPart(r, 2, 1)}
	},
	'▌': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{leftPart(r, 2, 1)} },
	'▐': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{rightPart(r, 2, 1)}
	},
	'▁': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{lowerPart(r, 8, 1)} },
	'▂': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{lowerPart(r, 8, 2)} },
	'▃': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{lowerPart(r, 8, 3)} },
	'▅': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{lowerPart(r, 8, 5)} },
	'▆': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{lowerPart(r, 8, 6)} },
	'▇': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{lowerPart(r, 8, 7)} },
	'▔': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{upperPart(r, 8, 1)} },
	'▏': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{leftPart(r, 8, 1)} },
	'▎': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{leftPart(r, 8, 2)} },
	'▍': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{leftPart(r, 8, 3)} },
	'▋': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{leftPart(r, 8, 5)} },
	'▊': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{leftPart(r, 8, 6)} },
	'▉': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{leftPart(r, 8, 7)} },
	'▕': func(r image.Rectangle) []image.Rectangle { return []image.Rectangle{rightPart(r, 8, 1)} },
	// Квадранты.
	'▖': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{lowerPart(leftPart(r, 2, 1), 2, 1)}
	},
	'▗': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{lowerPart(rightPart(r, 2, 1), 2, 1)}
	},
	'▘': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{upperPart(leftPart(r, 2, 1), 2, 1)}
	},
	'▝': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{upperPart(rightPart(r, 2, 1), 2, 1)}
	},
	'▚': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{upperPart(leftPart(r, 2, 1), 2, 1),
			lowerPart(rightPart(r, 2, 1), 2, 1)}
	},
	'▞': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{upperPart(rightPart(r, 2, 1), 2, 1),
			lowerPart(leftPart(r, 2, 1), 2, 1)}
	},
	'▙': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{leftPart(r, 2, 1),
			lowerPart(rightPart(r, 2, 1), 2, 1)}
	},
	'▛': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{leftPart(r, 2, 1),
			upperPart(rightPart(r, 2, 1), 2, 1)}
	},
	'▜': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{rightPart(r, 2, 1),
			upperPart(leftPart(r, 2, 1), 2, 1)}
	},
	'▟': func(r image.Rectangle) []image.Rectangle {
		return []image.Rectangle{rightPart(r, 2, 1),
			lowerPart(leftPart(r, 2, 1), 2, 1)}
	},
}

// охватывает ли таблица символ (иначе рисуем шрифтом).
func boxVectorSupported(r rune) bool {
	if _, ok := boxArms[r]; ok {
		return true
	}
	if _, ok := boxBlock[r]; ok {
		return true
	}
	return r == '░' || r == '▒' || r == '▓'
}

// drawBoxVector рисует символ псевдографики линиями в прямоугольник клетки.
// Возвращает false, если символ не поддерживается (рисуем шрифтом).
func drawBoxVector(img *image.RGBA, rect image.Rectangle, r rune, col color.RGBA) bool {
	if rect.Empty() || !boxVectorSupported(r) {
		return false
	}
	src := &image.Uniform{col}
	fill := func(area image.Rectangle) {
		area = area.Intersect(img.Bounds())
		if !area.Empty() {
			draw.Draw(img, area, src, image.Point{}, draw.Over)
		}
	}
	if fn, ok := boxBlock[r]; ok {
		for _, part := range fn(rect) {
			fill(part)
		}
		return true
	}
	switch r {
	case '░':
		boxShade(fill, rect, shadeQuarter)
		return true
	case '▒':
		boxShade(fill, rect, shadeHalf)
		return true
	case '▓':
		boxShade(fill, rect, shadeThreeQuarters)
		return true
	case '╱':
		boxDiagonal(fill, rect, false)
		return true
	case '╲':
		boxDiagonal(fill, rect, true)
		return true
	case '╳':
		boxDiagonal(fill, rect, false)
		boxDiagonal(fill, rect, true)
		return true
	}
	arms := boxArms[r]
	cx := (rect.Min.X + rect.Max.X) / 2
	cy := (rect.Min.Y + rect.Max.Y) / 2
	th := 1
	if rect.Dy() >= 28 {
		th = 2
	}
	// Плечо рисуется от центра клетки до её края: соседние клетки дают
	// стык «край в край», поэтому щелей нет ни при каком шрифте.
	drawArm := func(style uint8, vertical bool, forward bool) {
		if style == boxNone {
			return
		}
		thick := th
		if style == boxHeavy {
			thick = th + 1
		}
		offsets := []int{0}
		if style == boxDouble {
			thick = 1
			offsets = []int{-th, th}
		}
		for _, off := range offsets {
			var area image.Rectangle
			if vertical {
				y0, y1 := cy, rect.Max.Y
				if !forward {
					y0, y1 = rect.Min.Y, cy+thick
				}
				x0 := cx + off - thick/2
				area = image.Rect(x0, y0, x0+thick, y1)
			} else {
				x0, x1 := cx, rect.Max.X
				if !forward {
					x0, x1 = rect.Min.X, cx+thick
				}
				y0 := cy + off - thick/2
				area = image.Rect(x0, y0, x1, y0+thick)
			}
			fill(area)
		}
	}
	drawArm(arms[0], true, false)  // вверх
	drawArm(arms[1], true, true)   // вниз
	drawArm(arms[2], false, false) // влево
	drawArm(arms[3], false, true)  // вправо
	return true
}

// Плотность штриховки блоков (U+2591..U+2593).
type shadeMode int

const (
	shadeQuarter       shadeMode = iota // ░ - 25%
	shadeHalf                           // ▒ - 50%
	shadeThreeQuarters                  // ▓ - 75%
)

// boxShade заливает долю пикселей клетки шахматным узором, как в
// терминальных шрифтах: 25% - каждый второй пиксель в каждой второй
// строке, 50% - шахматка, 75% - дополнение 25%.
func boxShade(fill func(image.Rectangle), rect image.Rectangle, mode shadeMode) {
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			even := (x-rect.Min.X)%2 == 0 && (y-rect.Min.Y)%2 == 0
			var on bool
			switch mode {
			case shadeQuarter:
				on = even
			case shadeHalf:
				on = (x-rect.Min.X+y-rect.Min.Y)%2 == 0
			case shadeThreeQuarters:
				on = !even
			}
			if on {
				fill(image.Rect(x, y, x+1, y+1))
			}
		}
	}
}

// boxDiagonal рисует диагональ клетки (1 пиксель).
func boxDiagonal(fill func(image.Rectangle), rect image.Rectangle, down bool) {
	w, h := rect.Dx(), rect.Dy()
	steps := w
	if h > steps {
		steps = h
	}
	for i := 0; i < steps; i++ {
		x := rect.Min.X + i*w/steps
		y := rect.Min.Y + i*h/steps
		if down {
			y = rect.Max.Y - 1 - i*h/steps
		}
		fill(image.Rect(x, y, x+1, y+1))
	}
}

// upperPart - верхняя доля num/of высоты прямоугольника.
func upperPart(r image.Rectangle, of, num int) image.Rectangle {
	return image.Rect(r.Min.X, r.Min.Y, r.Max.X,
		r.Min.Y+(r.Dy()*num+of-1)/of)
}

// lowerPart - нижняя доля num/of высоты.
func lowerPart(r image.Rectangle, of, num int) image.Rectangle {
	h := (r.Dy()*num + of - 1) / of
	return image.Rect(r.Min.X, r.Max.Y-h, r.Max.X, r.Max.Y)
}

// leftPart - левая доля num/of ширины.
func leftPart(r image.Rectangle, of, num int) image.Rectangle {
	return image.Rect(r.Min.X, r.Min.Y, r.Min.X+(r.Dx()*num+of-1)/of, r.Max.Y)
}

// rightPart - правая доля num/of ширины.
func rightPart(r image.Rectangle, of, num int) image.Rectangle {
	w := (r.Dx()*num + of - 1) / of
	return image.Rect(r.Max.X-w, r.Min.Y, r.Max.X, r.Max.Y)
}

// EOF: "box.go"
