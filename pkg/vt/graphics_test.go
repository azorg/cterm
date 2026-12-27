// File: "graphics_test.go"

package vt

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Test_Graphics_Mask - разбор политики terminal.graphics (SPEC IMG).
// spec: REQ-IMG-003
func Test_Graphics_Mask(t *testing.T) {
	cases := []struct {
		in   string
		want GraphicsMask
		ok   bool
	}{
		{"", GraphicsAll, true},
		{"all", GraphicsAll, true},
		{"off", GraphicsOff, true},
		{"sixel", GraphicsSixelMask, true},
		{"KITTY", GraphicsKittyMask, true},
		{"iterm2", GraphicsITerm2Mask, true},
		{"sixel,kitty", GraphicsSixelMask | GraphicsKittyMask, true},
		{" bad ", GraphicsOff, false},
	}
	for _, c := range cases {
		got, ok := ParseGraphicsMask(c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("ParseGraphicsMask(%q) = %v,%v want %v,%v",
				c.in, got, ok, c.want, c.ok)
		}
	}
	if MaskString(GraphicsAll) != "all" || MaskString(GraphicsOff) != "off" {
		t.Errorf("MaskString: %q %q", MaskString(GraphicsAll),
			MaskString(GraphicsOff))
	}
	if MaskString(GraphicsSixelMask|GraphicsKittyMask) != "sixel,kitty" {
		t.Errorf("MaskString list: %q",
			MaskString(GraphicsSixelMask|GraphicsKittyMask))
	}
}

// pngBytes кодирует однотонную картинку w×h в PNG.
func pngBytes(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return buf.Bytes()
}

// Test_Graphics_ITerm2 - OSC 1337 File=: PNG, размеры в клетках/px,
// doNotMoveCursor, политика.
// spec: REQ-IMG-001, REQ-IMG-003
func Test_Graphics_ITerm2(t *testing.T) {
	term := MustNew(20, 10)
	term.SetCellSize(8, 16)
	png := pngBytes(t, 16, 16, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	seq := "\x1b]1337;File=inline=1;width=2;height=1:" +
		base64.StdEncoding.EncodeToString(png) + "\x1b\\"
	term.Write([]byte(seq))
	imgs := term.VisibleImages(0, nil)
	if len(imgs) != 1 {
		t.Fatalf("VisibleImages = %d, want 1", len(imgs))
	}
	g := imgs[0]
	if g.Protocol != GraphicsITerm2 || g.ImageWidth != 16 || g.ImageHeight != 16 {
		t.Fatalf("image meta: %+v", g)
	}
	if g.Col != 0 || g.Row != 0 || g.Cols != 2 || g.Rows != 1 {
		t.Fatalf("placement: col=%d row=%d cols=%v rows=%v",
			g.Col, g.Row, g.Cols, g.Rows)
	}
	if g.Pix[0] != 255 || g.Pix[3] != 255 {
		t.Fatalf("pixel: %v", g.Pix[:4])
	}
	// Курсор после изображения: начало строки под ним.
	if cx, cy, _ := term.Cursor(); cx != 0 || cy != 1 {
		t.Fatalf("cursor after image = %d,%d want 0,1", cx, cy)
	}

	// doNotMoveCursor=1: курсор остаётся на месте.
	term2 := MustNew(20, 10)
	term2.SetCellSize(8, 16)
	seq2 := "\x1b]1337;File=inline=1;width=1;height=1;doNotMoveCursor=1:" +
		base64.StdEncoding.EncodeToString(png) + "\x07"
	term2.Write([]byte(seq2))
	if _, cy, _ := term2.Cursor(); cy != 0 {
		t.Fatalf("doNotMoveCursor cursor row = %d, want 0", cy)
	}

	// Политика off: последовательность игнорируется.
	term3 := MustNew(20, 10)
	term3.SetGraphics(GraphicsOff)
	term3.Write([]byte(seq))
	if imgs := term3.VisibleImages(0, nil); len(imgs) != 0 {
		t.Fatalf("off: VisibleImages = %d", len(imgs))
	}
}

// Test_Graphics_ITerm2_Aspect - width=auto/px и сохранение пропорций.
// spec: REQ-IMG-005
func Test_Graphics_ITerm2_Aspect(t *testing.T) {
	term := MustNew(20, 10)
	term.SetCellSize(8, 16)
	png := pngBytes(t, 32, 16, color.RGBA{R: 0, G: 255, B: 0, A: 255})
	// width=4 клетки = 32 px, preserveAspectRatio=1 (по умолчанию):
	// высота 16 px = 1 клетка.
	seq := "\x1b]1337;File=inline=1;width=4:" +
		base64.StdEncoding.EncodeToString(png) + "\x1b\\"
	term.Write([]byte(seq))
	imgs := term.VisibleImages(0, nil)
	if len(imgs) != 1 || imgs[0].Cols != 4 || imgs[0].Rows != 1 {
		t.Fatalf("aspect placement: %+v", imgs)
	}
	// Ширина в пикселях: 24px = 3 клетки.
	term2 := MustNew(20, 10)
	term2.SetCellSize(8, 16)
	seq2 := "\x1b]1337;File=inline=1;width=24px;preserveAspectRatio=0;height=16px:" +
		base64.StdEncoding.EncodeToString(png) + "\x1b\\"
	term2.Write([]byte(seq2))
	imgs = term2.VisibleImages(0, nil)
	if len(imgs) != 1 || imgs[0].Cols != 3 || imgs[0].Rows != 1 {
		t.Fatalf("px placement: %+v", imgs)
	}
}

// kittyPNGSeq собирает APC G с PNG-payload.
func kittyPNGSeq(control string, png []byte) string {
	return "\x1b_G" + control + ";" +
		base64.StdEncoding.EncodeToString(png) + "\x1b\\"
}

// Test_Graphics_KittyIDs проверяет независимость изображений и размещений (0253).
// spec: REQ-IMG-001
func Test_Graphics_KittyIDs(t *testing.T) {
	term := MustNew(80, 24)
	first := pngBytes(t, 1, 1, color.RGBA{R: 255, A: 255})
	second := pngBytes(t, 1, 1, color.RGBA{B: 255, A: 255})
	term.Write([]byte(kittyPNGSeq("a=T,f=100,i=1968813525,p=4294967295", first)))
	term.Write([]byte(kittyPNGSeq("a=T,f=100,i=1881953628,p=2147483648", second)))
	imgs := term.VisibleImages(0, nil)
	if len(imgs) != 2 || imgs[0].ID != 1968813525 || imgs[1].ID != 1881953628 ||
		imgs[0].Pix[0] != 255 || imgs[1].Pix[2] != 255 {
		t.Fatalf("images not independent: %+v", imgs)
	}
	term.Write([]byte(kittyPNGSeq("a=d,d=p,p=4294967295", nil)))
	imgs = term.VisibleImages(0, nil)
	if len(imgs) != 1 || imgs[0].ID != 1881953628 {
		t.Fatalf("wrong placement deleted: %+v", imgs)
	}
	for _, field := range []string{"i=4294967296", "p=-1", "i=bad"} {
		term.Write([]byte(kittyPNGSeq("a=T,f=100,"+field, first)))
		if len(term.VisibleImages(0, nil)) != 1 {
			t.Fatalf("accepted invalid ID: %s", field)
		}
	}
}

// Test_Graphics_Kitty - передача/показ PNG, чанки, запрос, ответы.
// spec: REQ-IMG-001, REQ-IMG-005
func Test_Graphics_Kitty(t *testing.T) {
	term := MustNew(20, 10)
	term.SetCellSize(8, 16)
	var mu sync.Mutex
	var replies []string
	term.SetCallbacks(Callbacks{Reply: func(b []byte) {
		mu.Lock()
		replies = append(replies, string(b))
		mu.Unlock()
	}})
	png := pngBytes(t, 16, 16, color.RGBA{R: 0, G: 0, B: 255, A: 255})
	term.Write([]byte(kittyPNGSeq("a=T,f=100,i=7,c=3,r=2", png)))
	imgs := term.VisibleImages(0, nil)
	if len(imgs) != 1 {
		t.Fatalf("visible: %d", len(imgs))
	}
	if imgs[0].ID != 7 || imgs[0].Protocol != GraphicsKitty ||
		imgs[0].Cols != 3 || imgs[0].Rows != 2 {
		t.Fatalf("placement: %+v", imgs[0])
	}
	if _, cy, _ := term.Cursor(); cy != 2 {
		t.Fatalf("cursor row = %d, want 2", cy)
	}
	// Запрос поддержки отвечает OK с id (по умолчанию 31).
	term.Write([]byte("\x1b_Ga=q,i=9\x1b\\"))
	term.Write([]byte("\x1b_Ga=q\x1b\\"))
	mu.Lock()
	got := strings.Join(replies, "")
	mu.Unlock()
	if !strings.Contains(got, "i=9;OK") || !strings.Contains(got, "i=31;OK") {
		t.Fatalf("replies = %q", got)
	}

	// Чанки: base64 делится на две части, m=1 затем m=0.
	term2 := MustNew(20, 10)
	b64 := base64.StdEncoding.EncodeToString(png)
	mid := len(b64) / 2
	term2.Write([]byte("\x1b_Ga=T,f=100,i=3,m=1;" + b64[:mid] + "\x1b\\"))
	if l := len(term2.VisibleImages(0, nil)); l != 0 {
		t.Fatalf("до последнего чанка видно %d", l)
	}
	term2.Write([]byte("\x1b_Gm=0;" + b64[mid:] + "\x1b\\"))
	if imgs := term2.VisibleImages(0, nil); len(imgs) != 1 || imgs[0].ID != 3 {
		t.Fatalf("после чанков: %+v", imgs)
	}

	// a=p ставит ранее переданное изображение.
	term2.Write([]byte("\x1b_Ga=p,i=3,c=2,r=1,X=8,Y=0\x1b\\"))
	if imgs := term2.VisibleImages(0, nil); len(imgs) != 2 {
		t.Fatalf("после a=p: %d", len(imgs))
	} else {
		found := false
		for _, g := range imgs {
			if g.Cols == 2 && g.Rows == 1 && g.OffsetX == 1 {
				found = true
			}
		}
		if !found {
			t.Fatalf("a=p не учёл X=8: %+v", imgs)
		}
	}

	// Удаление a=d,d=a.
	term2.Write([]byte("\x1b_Ga=d,d=a\x1b\\"))
	if l := len(term2.VisibleImages(0, nil)); l != 0 {
		t.Fatalf("после delete видно %d", l)
	}
}

// Test_Graphics_Kitty_RawAndDelete - сырые RGB/RGBA, удаление по id,
// ошибка на неподдерживаемую передачу через файл.
// spec: REQ-IMG-004, REQ-IMG-005
func Test_Graphics_Kitty_RawAndDelete(t *testing.T) {
	term := MustNew(20, 10)
	term.SetCellSize(8, 16)
	var mu sync.Mutex
	var replies string
	term.SetCallbacks(Callbacks{Reply: func(b []byte) {
		mu.Lock()
		replies += string(b)
		mu.Unlock()
	}})
	// RGB 2x2, f=24, s=2,v=2.
	rgb := []byte{255, 0, 0, 0, 255, 0, 0, 0, 255, 255, 255, 0}
	seq := "\x1b_Ga=T,f=24,i=5,s=2,v=2,c=1,r=1;" +
		base64.StdEncoding.EncodeToString(rgb) + "\x1b\\"
	term.Write([]byte(seq))
	imgs := term.VisibleImages(0, nil)
	if len(imgs) != 1 || imgs[0].Pix[0] != 255 {
		t.Fatalf("raw RGB: %+v", imgs)
	}
	// Удаление по id освобождает данные.
	term.Write([]byte("\x1b_Ga=d,d=i,i=5\x1b\\"))
	if l := len(term.VisibleImages(0, nil)); l != 0 {
		t.Fatalf("после d=i видно %d", l)
	}
	// t=f (файл) отвергается ENOTSUP, файл не читается.
	term.Write([]byte("\x1b_Ga=t,f=100,i=6,t=f;/etc/passwd\x1b\\"))
	mu.Lock()
	got := replies
	mu.Unlock()
	if !strings.Contains(got, "ENOTSUP") {
		t.Fatalf("t=f reply = %q", got)
	}
	// Неверные размеры сырых данных: EINVAL, без паники.
	term.Write([]byte("\x1b_Ga=T,f=32,i=8,s=2,v=2;" +
		base64.StdEncoding.EncodeToString([]byte{1, 2, 3, 4}) + "\x1b\\"))
	if l := len(term.VisibleImages(0, nil)); l != 0 {
		t.Fatalf("битые сырые данные: %d", l)
	}
}

// Test_Graphics_Sixel - DCS q: палитра, повтор, фон, размещение, лимит.
// spec: REQ-IMG-001, REQ-IMG-005
func Test_Graphics_Sixel(t *testing.T) {
	term := MustNew(20, 10)
	term.SetCellSize(8, 16)
	// Красный цвет #1, 3 колонки по 6 пикселей, затем следующая полоса 1 px.
	// '~' = полные 6 бит, '@' = бит 0 (верхний пиксель).
	seq := "\x1bPq\"1;1;3;7#1;2;100;0;0#1~~~-@\x1b\\"
	term.Write([]byte(seq))
	imgs := term.VisibleImages(0, nil)
	if len(imgs) != 1 {
		t.Fatalf("VisibleImages = %d, want 1", len(imgs))
	}
	g := imgs[0]
	if g.Protocol != GraphicsSixel || g.ImageWidth != 3 || g.ImageHeight != 7 {
		t.Fatalf("sixel meta: %+v", g)
	}
	if g.Pix[0] != 255 || g.Pix[1] != 0 || g.Pix[3] != 255 {
		t.Fatalf("sixel pixel: %v", g.Pix[:4])
	}
	if g.Cols <= 0 || g.Rows <= 0 {
		t.Fatalf("sixel placement: %+v", g)
	}
	// Курсор сдвинут на строку под изображением (ceil(7/16)=1).
	if _, cy, _ := term.Cursor(); cy != 1 {
		t.Fatalf("cursor row = %d, want 1", cy)
	}

	// Бомба: огромный повтор отвергается, паники нет.
	term.Write([]byte("\x1bPq#1~!999999~\x1b\\"))
	if l := len(term.VisibleImages(0, nil)); l != 1 {
		t.Fatalf("бомба добавила изображение: %d", l)
	}
}

// Test_Graphics_ScrollAndClear - прокрутка сдвигает размещения, ED/RIS
// очищают, alternate screen не смешивает экраны.
// spec: REQ-IMG-002, REQ-IMG-006
func Test_Graphics_ScrollAndClear(t *testing.T) {
	term := MustNew(20, 5)
	term.SetCellSize(8, 16)
	png := pngBytes(t, 8, 32, color.RGBA{R: 0, G: 255, B: 0, A: 255})
	seq := "\x1b]1337;File=inline=1;width=1;height=2;doNotMoveCursor=1:" +
		base64.StdEncoding.EncodeToString(png) + "\x1b\\"
	term.Write([]byte(seq))
	// Прокрутка на 1 строку -> размещение на -1 (частично видно).
	term.Write([]byte("\x1b[5;1H\n"))
	imgs := term.VisibleImages(0, nil)
	if len(imgs) != 1 || imgs[0].Row != -1 {
		t.Fatalf("после прокрутки: %+v", imgs)
	}
	// Ещё 2 строки прокрутки: изображение полностью ушло.
	term.Write([]byte("\n\n"))
	if l := len(term.VisibleImages(0, nil)); l != 0 {
		t.Fatalf("изображение не ушло при прокрутке: %d", l)
	}
	// Новое изображение + ED 2 очищает.
	term.Write([]byte("\x1b[1;1H" + seq))
	if l := len(term.VisibleImages(0, nil)); l != 1 {
		t.Fatalf("новое изображение: %d", l)
	}
	term.Write([]byte("\x1b[2J"))
	if l := len(term.VisibleImages(0, nil)); l != 0 {
		t.Fatalf("ED 2 не очистил изображения: %d", l)
	}
	// Alternate screen: своё изображение, при выходе основное не трогается.
	term.Write([]byte("\x1b[1;1H" + seq))
	term.Write([]byte("\x1b[?1049h"))
	if l := len(term.VisibleImages(0, nil)); l != 0 {
		t.Fatalf("alt screen унаследовал изображения: %d", l)
	}
	term.Write([]byte("\x1b[1;1H" + seq))
	if l := len(term.VisibleImages(0, nil)); l != 1 {
		t.Fatalf("alt screen: %d", l)
	}
	term.Write([]byte("\x1b[?1049l"))
	if l := len(term.VisibleImages(0, nil)); l != 1 {
		t.Fatalf("основной экран потерял изображение: %d", l)
	}
}

// Test_Graphics_SplitAndLimits - последовательность, пришедшая по байтам,
// разбирается целиком; недоверенный поток не паникует; смесь с текстом.
// spec: REQ-IMG-001, REQ-IMG-004
func Test_Graphics_SplitAndLimits(t *testing.T) {
	term := MustNew(20, 10)
	term.SetCellSize(8, 16)
	png := pngBytes(t, 8, 8, color.RGBA{R: 255, G: 255, B: 0, A: 255})
	seq := kittyPNGSeq("a=T,f=100,i=1,c=1,r=1", png) + "ok\x1b_Ga=q\x1b\\"
	for i := 0; i < len(seq); i++ {
		term.Write([]byte{seq[i]})
	}
	if imgs := term.VisibleImages(0, nil); len(imgs) != 1 {
		t.Fatalf("разбитый по байтам поток: %d", len(imgs))
	}
	// Экран не заполнен мусором от escape-последовательностей.
	if got := term.ScreenText(); !strings.Contains(got, "ok") {
		t.Fatalf("текст потерян: %q", got)
	}
	// Огромные/битые последовательности не паникуют и не создают картинок.
	for _, bad := range []string{
		"\x1b]1337;File=inline=1:" + strings.Repeat("!", 100) + "\x1b\\",
		"\x1b_Ga=T,f=24,s=999999,v=999999;" + base64.StdEncoding.EncodeToString([]byte{1}) + "\x1b\\",
		"\x1bPq\"1;1;999999;999999~!100000000~\x1b\\",
		"\x1b_Ga=q,i=0\x07", // BEL не завершает kitty-ответ корректно - игнор
	} {
		term.Write([]byte(bad))
	}
	if l := len(term.VisibleImages(0, nil)); l != 1 {
		t.Fatalf("битые последовательности создали изображения: %d", l)
	}
}

// Test_Graphics_CacheLimit - бюджет кэша: старые изображения вытесняются,
// число хранимых ограничено.
// spec: REQ-IMG-004
func Test_Graphics_CacheLimit(t *testing.T) {
	term := MustNew(20, 10)
	term.SetCellSize(8, 16)
	// 16 картинок 128x128 (64 КБ RGBA): 4 МБ, в пределах бюджета.
	png := pngBytes(t, 64, 64, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	b64 := base64.StdEncoding.EncodeToString(png)
	for i := 1; i <= maxGraphicsImages+2; i++ {
		term.Write([]byte("\x1b_Ga=T,f=100,i=" + strconv.Itoa(i) +
			",c=1,r=1;" + b64 + "\x1b\\"))
	}
	if n := len(term.VisibleImages(0, nil)); n > maxGraphicsPlacements {
		t.Fatalf("размещений больше предела: %d", n)
	}
	// Каждое новое изображение вытесняет старое: старый id недоступен.
	term.Write([]byte("\x1b_Ga=p,i=1,c=1,r=1\x1b\\"))
	// a=p без изображения не создаёт размещение; ошибок нет.
	if n := len(term.VisibleImages(0, nil)); n > maxGraphicsPlacements {
		t.Fatalf("a=p после вытеснения: %d", n)
	}
}
