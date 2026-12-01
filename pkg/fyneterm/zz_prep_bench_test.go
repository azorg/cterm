// File: "zz_prep_bench_test.go"

package fyneterm

import (
	"image"
	"testing"
)

func zzPrepSrc() image.Image { return testWallpaper(1920, 1080) }

func Benchmark_Prep_ScaleCover(b *testing.B) {
	src := zzPrepSrc()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if scaleCover(src, 1800, 855) == nil {
			b.Fatal("nil")
		}
	}
}

func Benchmark_Prep_BoxBlur(b *testing.B) {
	src := scaleCover(zzPrepSrc(), 1800, 855)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if boxBlur(src, 8) == nil {
			b.Fatal("nil")
		}
	}
}

func Benchmark_Prep_DesktopZoomed(b *testing.B) {
	src := zzPrepSrc()
	screen := image.Rect(0, 0, 1800, 855)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if desktopImage(src, screen, DesktopZoomed) == nil {
			b.Fatal("nil")
		}
	}
}

// EOF: "zz_prep_bench_test.go"
