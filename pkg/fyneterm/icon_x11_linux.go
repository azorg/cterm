// File: "icon_x11_linux.go"

package fyneterm

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"unsafe"
)

// propModeReplace - PropModeReplace для XChangeProperty.
const propModeReplace = 0

// iconSizes - размеры иконки, отправляемые в _NET_WM_ICON.
//
// Один большой размер отправлять нельзя: запрос X11 ограничен 262140
// байтами, а иконка 256x256 - это уже 262 160 байт, и сервер отвечает
// BadLength (свойство остаётся ПУСТЫМ). Поэтому, как принято в EWMH,
// отправляем набор размеров: оконный менеджер выберет подходящий.
var iconSizes = []int{128, 64, 48, 32, 16}

// SetWindowIcon ставит иконку главного окна в свойство _NET_WM_ICON
// (Linux/X11): её показывают панель задач, док-панель и заголовок окна.
//
// Иконка передаётся PNG-файлом: он декодируется здесь же и уменьшается
// до набора размеров. Значения _NET_WM_ICON - ARGB по 32 бита на точку,
// упакованные в младшие 32 бита long (историческая особенность ABI Xlib).
//
// Зачем сами, если у Fyne есть Window.SetIcon: Fyne 2.8 до X11 иконку не
// доносит (свойство остаётся пустым, панель задач показывает заглушку
// WM), поэтому ставим её напрямую через Xlib (SPEC W13). На других ОС
// Fyne справляется сам, там эта функция возвращает
// ErrUnsupportedPlatform.
func SetWindowIcon(data []byte) error {
	if err := x11.connect(); err != nil {
		return err
	}
	icon, err := iconCardinals(data)
	if err != nil {
		return err
	}
	x11.mu.Lock()
	defer x11.mu.Unlock()

	win, ok := x11.mainWindow()
	if !ok {
		return fmt.Errorf("%w: _NET_WM_PID=%d", ErrNoWindow, os.Getpid())
	}
	x11.setIconOn(win, icon)
	return nil
}

// SetWindowIconByTitle ставит _NET_WM_ICON вспомогательному окну процесса с
// заданным заголовком (окна настроек и справки).
//
// Иначе на панели задач у этих окон нет своей иконки, и WM показывает
// заглушку или масштабирует иконку приложения так, что знак «$_» пропадает
// (баг 2026.11.20: «иконка cterm без $_»).
func SetWindowIconByTitle(title string, data []byte) error {
	if err := x11.connect(); err != nil {
		return err
	}
	icon, err := iconCardinals(data)
	if err != nil {
		return err
	}
	x11.mu.Lock()
	defer x11.mu.Unlock()

	main, ok := x11.mainWindow()
	if !ok {
		return fmt.Errorf("%w: _NET_WM_PID=%d", ErrNoWindow, os.Getpid())
	}
	win, ok := x11.findWindowByTitle(main, title)
	if !ok {
		return fmt.Errorf("%w: title %q", ErrNoWindow, title)
	}
	x11.setIconOn(win, icon)
	return nil
}

// setIconOn записывает подготовленный список CARDINAL в _NET_WM_ICON окна.
func (c *x11Client) setIconOn(win uintptr, icon []uint64) {
	if win == 0 || len(icon) == 0 {
		return
	}
	words := make([]uintptr, len(icon))
	for i, v := range icon {
		words[i] = uintptr(v)
	}
	c.xChangeProperty(c.dpy, win, c.icon, xaCardinal, 32,
		propModeReplace, (*byte)(unsafe.Pointer(&words[0])), int32(len(words)))
	c.xFlush(c.dpy)
}

// iconCardinals упаковывает PNG в список CARDINAL для _NET_WM_ICON: для
// каждого размера - ширина, высота и w*h значений ARGB.
func iconCardinals(data []byte) ([]uint64, error) {
	if len(data) > maxImageBytes {
		return nil, fmt.Errorf("%w: image too large", ErrBadIcon)
	}
	if cfg, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadIcon, err)
	} else if cfg.Width > maxImageDim || cfg.Height > maxImageDim ||
		cfg.Width*cfg.Height > maxImagePixels {
		return nil, fmt.Errorf("%w: image dimensions too large", ErrBadIcon)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadIcon, err)
	}
	src := img.Bounds()
	if src.Dx() <= 0 || src.Dy() <= 0 {
		return nil, fmt.Errorf("%w: empty image", ErrBadIcon)
	}
	var out []uint64
	for _, size := range iconSizes {
		if size > min(src.Dx(), src.Dy()) {
			continue
		}
		small := downscale(img, size)
		out = append(out, uint64(size), uint64(size))
		for i := 0; i < size*size; i++ {
			// NRGBA (без премультипликации), как в PNG: _NET_WM_ICON
			// хранит цвет и альфу независимо.
			c := color.NRGBA{R: small.Pix[i*4], G: small.Pix[i*4+1],
				B: small.Pix[i*4+2], A: small.Pix[i*4+3]}
			out = append(out, uint64(c.A)<<24|uint64(c.R)<<16|
				uint64(c.G)<<8|uint64(c.B))
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: %dx%d", ErrBadIcon, src.Dx(), src.Dy())
	}
	return out, nil
}

// downscale уменьшает изображение до квадрата size x size усреднением
// блоков пикселей (иконки квадратные; сглаживание нужно, чтобы мелкие
// размеры не «звенели»).
func downscale(img image.Image, size int) *image.NRGBA {
	src := img.Bounds()
	sw, sh := src.Dx(), src.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		y0, y1 := y*sh/size, (y+1)*sh/size
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < size; x++ {
			x0, x1 := x*sw/size, (x+1)*sw/size
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, b, a, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					pr, pg, pb, pa := img.At(src.Min.X+sx, src.Min.Y+sy).RGBA()
					r += uint64(pr)
					g += uint64(pg)
					b += uint64(pb)
					a += uint64(pa)
					n++
				}
			}
			if n == 0 {
				continue
			}
			// RGBA() отдаёт премультиплицированные значения: усредняем
			// их, затем возвращаем цвет к NRGBA (делим на альфу), иначе
			// полупрозрачные пиксели темнели бы.
			r, g, b, a = r/n, g/n, b/n, a/n
			if a > 0 && a < 0xFFFF {
				r = clamp16(r * 0xFFFF / a)
				g = clamp16(g * 0xFFFF / a)
				b = clamp16(b * 0xFFFF / a)
			}
			i := dst.PixOffset(x, y)
			dst.Pix[i+0] = uint8(r >> 8)
			dst.Pix[i+1] = uint8(g >> 8)
			dst.Pix[i+2] = uint8(b >> 8)
			dst.Pix[i+3] = uint8(a >> 8)
		}
	}
	return dst
}

// clamp16 ограничивает значение 16-битным диапазоном.
func clamp16(v uint64) uint64 {
	if v > 0xFFFF {
		return 0xFFFF
	}
	return v
}

// EOF: "icon_x11_linux.go"
