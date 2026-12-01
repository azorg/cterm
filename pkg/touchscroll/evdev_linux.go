// File: "evdev_linux.go"

//go:build linux

package touchscroll

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Watch читает первый найденный мультитач-вход и передаёт шаги прокрутки в
// fn (вызывается из goroutine чтения; UI-обновления — через fyne.Do у
// вызывающего). Возвращает ошибку, если подходящего устройства нет или
// его нельзя открыть (нет прав): приложение обязано уметь работать без
// жеста.
func Watch(ctx context.Context, g *Gesture, fn func(dyLines int),
	logf func(string, ...any)) error {

	if g == nil || fn == nil {
		return fmt.Errorf("%w: gesture/callback", errBadArgs)
	}
	paths := Devices()
	if len(paths) == 0 {
		return fmt.Errorf("%w: нет мультитач-устройства", errNoDevice)
	}
	var lastErr error
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			lastErr = err
			continue
		}
		return readLoop(ctx, f, g, fn, logf)
	}
	return fmt.Errorf("%w: %v", errNoDevice, lastErr)
}

// readLoop читает события устройства до закрытия ctx.
func readLoop(ctx context.Context, f *os.File, g *Gesture, fn func(int),
	logf func(string, ...any)) error {

	defer f.Close()
	go func() {
		<-ctx.Done()
		_ = f.Close()
	}()
	if logf != nil {
		logf("touchscroll: чтение %s", f.Name())
	}
	buf := make([]byte, eventSize*64)
	for {
		n, err := f.Read(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		for off := 0; off+eventSize <= n; off += eventSize {
			ev := parseEvent(buf[off : off+eventSize])
			if lines, ok := g.Feed(ev); ok {
				fn(lines)
			}
		}
	}
}

// eventSize — размер struct input_event на платформе (см. evdev_size_*.go).
// parseEvent разбирает событие (см. там же).

// Devices возвращает пути /dev/input/event*, у которых объявлены
// ABS_MT_POSITION_X и ABS_MT_POSITION_Y (мультитач). Список сортируется:
// тачскрин/тачпад с MT идёт первым.
func Devices() []string {
	paths, _ := filepath.Glob("/dev/input/event*")
	sort.Strings(paths)
	var out []string
	for _, path := range paths {
		abs := filepath.Join("/sys/class/input", filepath.Base(path),
			"device", "capabilities", "abs")
		if supportsMT(abs) {
			out = append(out, path)
		}
	}
	return out
}

// supportsMT проверяет биты ABS_MT_POSITION_X/Y в capabilities/abs.
//
// Файл содержит hex-слова, СТАРШЕЕ слово первым (kernel bitmap_print_to_pagebuf);
// бит N лежит в слове (words-1-N/32), позиция N%32.
func supportsMT(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		// Часть устройств отдаёт capabilities по другому пути.
		data, err = os.ReadFile(strings.Replace(path, "/device/", "/", 1))
		if err != nil {
			return false
		}
	}
	words := strings.Fields(strings.TrimSpace(string(data)))
	if len(words) == 0 {
		return false
	}
	has := func(bit int) bool {
		idx := len(words) - 1 - bit/32
		if idx < 0 || idx >= len(words) {
			return false
		}
		v, err := strconv.ParseUint(words[idx], 16, 64)
		if err != nil {
			return false
		}
		return v&(1<<uint(bit%32)) != 0
	}
	return has(absMTX) && has(absMTY)
}

// errBadArgs/errNoDevice — sentinel-ошибки пакета.
var (
	errBadArgs  = fmt.Errorf("touchscroll: неверные аргументы")
	errNoDevice = fmt.Errorf("touchscroll: устройство недоступно")
)

// EOF: "evdev_linux.go"
