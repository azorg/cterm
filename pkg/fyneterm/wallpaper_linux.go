// File: "wallpaper_linux.go"

//go:build linux

package fyneterm

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"os/exec"
	"time"
)

// CaptureTimeout - предел ожидания xwd. Снимок экрана - синхронный
// запрос ко ВСЕМУ X-серверу (XGetImage корневого окна), и зависший
// X-сервер не должен подвешивать запуск терминала.
const CaptureTimeout = 5 * time.Second

// captureTimeout - действующий предел ожидания (тесты уменьшают его).
var captureTimeout = CaptureTimeout

// CaptureDesktop снимает снимок рабочего стола для псевдопрозрачности.
//
// Реализация для Linux/X11: вызывается утилита xwd (x11-apps) и
// разбирается формат XWD. На Wayland без XWayland снимок недоступен -
// в этом случае возвращается ошибка, и приложение может передать
// подложку файлом (Config.Wallpaper).
//
// ВНИМАНИЕ: в снимок попадают ВСЕ видимые окна, поэтому как подложка
// он годится только как явный выбор пользователя (--wallpaper screen).
// По умолчанию подложкой служат обои рабочего стола (DesktopWallpaper).
//
// Запрос ограничен CaptureTimeout: xwd читает весь экран через
// XGetImage, и на сбойном X-сервере/драйвере вызов может не вернуться.
func CaptureDesktop() (image.Image, error) {
	path, err := lookTool("xwd")
	if err != nil {
		return nil, fmt.Errorf("%w: xwd not found", ErrUnsupportedPlatform)
	}
	ctx, cancel := context.WithTimeout(context.Background(), captureTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-root", "-silent")
	// Потомок, унаследовавший каналы xwd, не должен держать запуск:
	// после срабатывания таймаута ожидание чтения обрывается.
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("%w: xwd timed out after %v",
				ErrUnsupportedPlatform, captureTimeout)
		}
		return nil, fmt.Errorf("%w: xwd: %v", ErrUnsupportedPlatform, err)
	}
	return parseXWD(out)
}

// parseXWD разбирает формат XWD (X Window Dump) в image.Image.
//
// Формат: 25 big-endian uint32 заголовка (100 байт) + имя окна, затем
// таблица цветов (ncolors * 12 байт) и пиксели.
func parseXWD(data []byte) (image.Image, error) {
	const headerWords = 25
	if len(data) < headerWords*4 {
		return nil, fmt.Errorf("%w: xwd header too short", ErrUnsupportedPlatform)
	}
	word := func(i int) uint32 {
		return binary.BigEndian.Uint32(data[i*4 : i*4+4])
	}
	headerSize := int(word(0))
	width := int(word(4))
	height := int(word(5))
	byteOrder := word(7) // 0 - LSBFirst, 1 - MSBFirst
	bitsPerPixel := int(word(11))
	bytesPerLine := int(word(12))
	ncolors := int(word(19))

	if width <= 0 || height <= 0 || width > maxImageDim || height > maxImageDim ||
		int64(width)*int64(height) > maxImagePixels {
		return nil, fmt.Errorf("%w: xwd bad size %dx%d", ErrUnsupportedPlatform, width, height)
	}
	if bitsPerPixel != 24 && bitsPerPixel != 32 {
		return nil, fmt.Errorf("%w: xwd unsupported depth %d",
			ErrUnsupportedPlatform, bitsPerPixel)
	}
	bpp := bitsPerPixel / 8
	if headerSize < headerWords*4 || ncolors < 0 || ncolors > 1<<20 {
		return nil, fmt.Errorf("%w: xwd bad header", ErrUnsupportedPlatform)
	}
	if bytesPerLine < width*bpp || bytesPerLine > len(data) {
		return nil, fmt.Errorf("%w: xwd bad bytes-per-line", ErrUnsupportedPlatform)
	}
	pixOffset64 := int64(headerSize) + int64(ncolors)*12
	pixEnd64 := pixOffset64 + int64(bytesPerLine)*int64(height)
	if pixOffset64 < int64(headerWords*4) || pixEnd64 > int64(len(data)) {
		return nil, fmt.Errorf("%w: xwd truncated pixels", ErrUnsupportedPlatform)
	}
	pixOffset := int(pixOffset64)

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		row := data[pixOffset+y*bytesPerLine:]
		if len(row) < width*bpp {
			return nil, fmt.Errorf("%w: xwd truncated row", ErrUnsupportedPlatform)
		}
		for x := 0; x < width; x++ {
			p := row[x*bpp : x*bpp+bpp]
			var r, g, b uint8
			if bpp == 3 {
				if byteOrder == 0 { // LSBFirst: B G R
					b, g, r = p[0], p[1], p[2]
				} else { // MSBFirst: R G B
					r, g, b = p[0], p[1], p[2]
				}
			} else if byteOrder == 0 { // LSBFirst: B G R X
				b, g, r = p[0], p[1], p[2]
			} else { // MSBFirst: X R G B
				r, g, b = p[1], p[2], p[3]
			}
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = r, g, b, 0xff
		}
	}
	return img, nil
}

// EOF: "wallpaper_linux.go"
