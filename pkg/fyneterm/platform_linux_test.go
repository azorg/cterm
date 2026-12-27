// File: "platform_linux_test.go"

//go:build linux

package fyneterm

import (
	"encoding/binary"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_LookTool_NoPATH проверяет поиск системных утилит без PATH (AUD-CT-04).
func Test_LookTool_NoPATH(t *testing.T) {
	dir := t.TempDir()
	tool := filepath.Join(dir, "mytool")
	require.NoError(t, os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o700))
	stubToolDirs(t, dir)

	got, err := lookTool("mytool")
	require.NoError(t, err)
	require.Equal(t, tool, got)

	// Абсолютный путь проверяется напрямую.
	got, err = lookTool(tool)
	require.NoError(t, err)
	require.Equal(t, tool, got)

	// В PATH есть, в системных каталогах (toolSearchDirs) нет — не найден.
	pathDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(pathDir, "evil"),
		[]byte("#!/bin/sh\n"), 0o700))
	t.Setenv("PATH", pathDir)
	if _, err := lookTool("evil"); err == nil {
		t.Fatal("lookTool used PATH")
	}
}

// Test_Audit2_ParseXWD24 - корректная раскладка 24bpp и проверка
// bytesPerLine/границ (AUD-2-31).
func Test_Audit2_ParseXWD24(t *testing.T) {
	mk := func(width, height, bpp, bpl, order uint32, pixels []byte) []byte {
		h := make([]byte, 100)
		put := func(i int, v uint32) { binary.BigEndian.PutUint32(h[i*4:], v) }
		put(0, 100)
		put(4, width)
		put(5, height)
		put(7, order)
		put(11, bpp)
		put(12, bpl)
		put(19, 0)
		return append(h, pixels...)
	}
	// 1x1 24bpp LSBFirst: B G R
	img, err := parseXWD(mk(1, 1, 24, 4, 0, []byte{1, 2, 3, 0}))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ := img.At(0, 0).RGBA()
	if r>>8 != 3 || g>>8 != 2 || b>>8 != 1 {
		t.Fatalf("LSB24 цвет: %d,%d,%d", r>>8, g>>8, b>>8)
	}
	// MSBFirst
	img, err = parseXWD(mk(1, 1, 24, 4, 1, []byte{3, 2, 1, 0}))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ = img.At(0, 0).RGBA()
	if r>>8 != 3 || g>>8 != 2 || b>>8 != 1 {
		t.Fatalf("MSB24 цвет: %d,%d,%d", r>>8, g>>8, b>>8)
	}
	// bytesPerLine меньше width*bpp — отказ.
	if _, err := parseXWD(mk(2, 1, 24, 3, 0, make([]byte, 8))); err == nil {
		t.Fatal("bytesPerLine<width*bpp принят")
	}
	// 32bpp LSB BGRX
	img, err = parseXWD(mk(1, 1, 32, 4, 0, []byte{1, 2, 3, 0}))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, _ = img.At(0, 0).RGBA()
	if r>>8 != 3 || g>>8 != 2 || b>>8 != 1 {
		t.Fatalf("LSB32 цвет: %d,%d,%d", r>>8, g>>8, b>>8)
	}
}

// Test_Wallpaper_ParseXWD проверяет разбор формата xwd.
func Test_Wallpaper_ParseXWD(t *testing.T) {
	const (
		w        = 2
		h        = 2
		headerSz = 100
	)
	data := make([]byte, headerSz+w*h*4)
	put := func(i int, v uint32) { binary.BigEndian.PutUint32(data[i*4:], v) }
	put(0, headerSz) // header_size
	put(2, 2)        // pixmap_format (ZPixmap)
	put(3, 24)       // depth
	put(4, w)        // width
	put(5, h)        // height
	put(7, 0)        // byte_order: LSBFirst
	put(11, 32)      // bits_per_pixel
	put(12, w*4)     // bytes_per_line
	put(19, 0)       // ncolors
	// Пиксели: BGRX, красный в (0,0), зелёный в (1,0).
	data[headerSz+0], data[headerSz+1], data[headerSz+2] = 0, 0, 255
	data[headerSz+4], data[headerSz+5], data[headerSz+6] = 0, 255, 0

	img, err := parseXWD(data)
	require.NoError(t, err)
	require.Equal(t, w, img.Bounds().Dx())
	c := img.At(0, 0).(color.RGBA)
	require.Equal(t, uint8(255), c.R)
	c = img.At(1, 0).(color.RGBA)
	require.Equal(t, uint8(255), c.G)
}

// Test_Wallpaper_ParseXWDBad проверяет отказ на битом xwd.
func Test_Wallpaper_ParseXWDBad(t *testing.T) {
	_, err := parseXWD([]byte("short"))
	require.ErrorIs(t, err, ErrUnsupportedPlatform)

	data := make([]byte, 100)
	binary.BigEndian.PutUint32(data[0:], 100)
	binary.BigEndian.PutUint32(data[16:], 0) // width = 0
	_, err = parseXWD(data)
	require.ErrorIs(t, err, ErrUnsupportedPlatform)
}

// Test_BellX11_Live - проверка на живом X-сервере (Xvfb в прогонах):
// XBell доходит до сервера и не падает. Без DISPLAY тест пропускается.
func Test_BellX11_Live(t *testing.T) {
	if os.Getenv("DISPLAY") == "" {
		t.Skip("нет DISPLAY")
	}
	if err := x11.connect(); err != nil {
		t.Skipf("нет X-сервера: %v", err)
	}
	require.True(t, bellX11(), "XBell на живом сервере")
}

// EOF: "platform_linux_test.go"
