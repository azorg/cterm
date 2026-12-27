// File: "const.go"

package vt

// Лимиты терминальной графики (SPEC IMG): защита от исчерпания памяти и
// времени на недоверенном потоке. Значения подобраны с запасом для
// обычных скриншотов и диаграмм и заведомо малы для «бомб».
const (
	// maxGraphicsEncoded - максимальный размер закодированного изображения
	// (PNG/JPEG/GIF или base64 после декодирования).
	maxGraphicsEncoded = 8 << 20
	// maxGraphicsB64 - максимальная длина base64-полезной нагрузки.
	maxGraphicsB64 = ((maxGraphicsEncoded + 2) / 3) * 4
	// maxGraphicsString - предел буфера одной графической строки
	// (OSC 1337, DCS sixel, APC kitty).
	maxGraphicsString = 12 << 20
	// maxGraphicsDim - предел стороны изображения в пикселях.
	maxGraphicsDim = 4096
	// maxGraphicsPixels - предел пикселей одного изображения (16 МиБ RGBA).
	maxGraphicsPixels = 4 << 20
	// maxGraphicsBytes - суммарный бюджет пикселей всех изображений терминала.
	maxGraphicsBytes = 64 << 20
	// maxGraphicsImages - предел числа хранимых изображений.
	maxGraphicsImages = 64
	// maxGraphicsPlacements - предел размещений на одном экране.
	maxGraphicsPlacements = 256
	// defaultCellW, defaultCellH - метрики клетки по умолчанию, пока
	// виджет не сообщил фактические (SetCellSize).
	defaultCellW = 8
	defaultCellH = 16
	// kittyDefaultReplyID - id ответа, если программа его не задала.
	kittyDefaultReplyID = 31
	// Параметры идентификаторов Kitty: десятичная запись uint32.
	kittyIDBase = 10
	kittyIDBits = 32
	// sixelBandBits - высота полосы sixel (6 пикселей).
	sixelBandBits = 6
	// sixelMaxColors - число регистров палитры sixel.
	sixelMaxColors = 256
	// sixelPercentMax - шкала компонент цвета sixel (0..100).
	sixelPercentMax = 100
	// sixelCharMin - первый печатный символ данных sixel ('?').
	sixelCharMin = 0x3f
	// maxPercent - полная шкала процентов для width/height iTerm2.
	maxPercent = 100
	// oscItermPrefix - начало OSC iTerm2 (OSC 1337), для которого
	// допустим буфер графического размера.
	oscItermPrefix = "1337;"
	// itermFilePrefix - подкоманда inline-изображения OSC 1337.
	itermFilePrefix = "File="
)
