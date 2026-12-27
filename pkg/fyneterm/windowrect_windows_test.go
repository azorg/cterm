// File: "windowrect_windows_test.go"

//go:build windows

package fyneterm

import (
	"errors"
	"image"
	"testing"
)

func Test_WindowScreenRectForHWND_VirtualOrigin(t *testing.T) {
	origin := image.Pt(-1920, -1080)
	size := image.Pt(4480, 2520)
	for _, tc := range []struct {
		name string
		a, b clientPoint
		want image.Rectangle
	}{
		{"negative", clientPoint{-1800, -960}, clientPoint{-1000, -360}, image.Rect(120, 120, 920, 720)},
		{"across monitors", clientPoint{-100, -50}, clientPoint{700, 550}, image.Rect(1820, 1030, 2620, 1630)},
		{"off screen", clientPoint{-2000, -1100}, clientPoint{-1200, -500}, image.Rect(-80, -20, 720, 580)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			screen, win, err := normalizeWindowRect(origin, size, tc.a, tc.b)
			if err != nil || screen != (image.Rectangle{Max: size}) || win != tc.want {
				t.Fatalf("screen=%v window=%v want=%v err=%v", screen, win, tc.want, err)
			}
		})
	}
}

func Test_WindowScreenRectForHWND_PhysicalDPI(t *testing.T) {
	// Клиент 800×600 DIP: имитируем уже пересчитанные Win32 углы.
	// Начало второго монитора не зависит от DPI клиентского окна.
	for _, dpi := range []int32{96, 120, 144, 192} {
		a := clientPoint{100, 50}
		b := clientPoint{a.x + 800*dpi/96, a.y + 600*dpi/96}
		screen, win, err := normalizeWindowRect(image.Pt(-1920, 0), image.Pt(5760, 2160), a, b)
		wantSize := image.Pt(800, 600).Mul(int(dpi)).Div(96)
		if err != nil || screen != image.Rect(0, 0, 5760, 2160) ||
			win.Min != image.Pt(2020, 50) || win.Size() != wantSize {
			t.Fatalf("dpi=%d screen=%v window=%v want size=%v err=%v", dpi, screen, win, wantSize, err)
		}
	}
}

func Test_WindowScreenRectForHWND_InvalidGeometry(t *testing.T) {
	for _, size := range []image.Point{{0, 1080}, {1920, -1}} {
		if _, _, err := normalizeWindowRect(image.Point{}, size, clientPoint{}, clientPoint{1, 1}); !errors.Is(err, ErrNoWindow) {
			t.Fatalf("screen size=%v: got %v, want ErrNoWindow", size, err)
		}
	}
	if _, _, err := normalizeWindowRect(image.Point{}, image.Pt(1, 1), clientPoint{}, clientPoint{}); !errors.Is(err, ErrNoWindow) {
		t.Fatalf("empty client: got %v, want ErrNoWindow", err)
	}
}

func Test_WindowScreenRectForHWND_InvalidHandle(t *testing.T) {
	for _, hwnd := range []uintptr{0, ^uintptr(0)} {
		screen, win, err := WindowScreenRectForHWND(hwnd)
		if !errors.Is(err, ErrNoWindow) || !screen.Empty() || !win.Empty() {
			t.Fatalf("hwnd=%#x screen=%v window=%v err=%v", hwnd, screen, win, err)
		}
	}
}

// EOF: "windowrect_windows_test.go"
