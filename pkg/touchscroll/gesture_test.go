// File: "gesture_test.go"

package touchscroll

import (
	"os"
	"path/filepath"
	"testing"
)

// feedSlot подаёт события одного слота и SYN_REPORT (как ядро).
func feedSlot(g *Gesture, slot int32, id int32, x, y int32) (int, bool) {
	g.Feed(Event{Type: evAbs, Code: absMTSlot, Value: slot})
	g.Feed(Event{Type: evAbs, Code: absMTTrackingID, Value: id})
	g.Feed(Event{Type: evAbs, Code: absMTX, Value: x})
	if lines, ok := g.Feed(Event{Type: evAbs, Code: absMTY, Value: y}); ok {
		return lines, ok
	}
	return g.Feed(Event{Type: evSyn, Code: synReport})
}

// moveSlot двигает палец слота (без смены tracking id).
func moveSlot(g *Gesture, slot int32, x, y int32) (int, bool) {
	g.Feed(Event{Type: evAbs, Code: absMTSlot, Value: slot})
	g.Feed(Event{Type: evAbs, Code: absMTX, Value: x})
	g.Feed(Event{Type: evAbs, Code: absMTY, Value: y})
	return g.Feed(Event{Type: evSyn, Code: synReport})
}

// liftSlot отпускает палец.
func liftSlot(g *Gesture, slot int32) {
	g.Feed(Event{Type: evAbs, Code: absMTSlot, Value: slot})
	g.Feed(Event{Type: evAbs, Code: absMTTrackingID, Value: -1})
	g.Feed(Event{Type: evSyn, Code: synReport})
}

// TestGesture_TwoFingerScroll - два пальца вверх/вниз дают строки,
// 1 палец и 3 пальца - нет.
func TestGesture_TwoFingerScroll(t *testing.T) {
	g := New(20) // строка 20 px, мёртвая зона 8 px

	// 1 палец: обычный тап, прокрутки нет.
	if lines, ok := feedSlot(g, 0, 1, 100, 500); ok || lines != 0 {
		t.Fatalf("один палец дал прокрутку: %d", lines)
	}
	moveSlot(g, 0, 100, 400)
	if lines, ok := moveSlot(g, 0, 100, 300); ok || lines != 0 {
		t.Fatalf("один палец при движении дал прокрутку: %d", lines)
	}

	// Второй палец: жест начался.
	liftSlot(g, 0)
	feedSlot(g, 0, 2, 100, 500)
	feedSlot(g, 1, 3, 140, 500)
	// Двигаем оба вверх на 60 px (три строки).
	moveSlot(g, 0, 100, 470)
	moveSlot(g, 1, 140, 470)
	total := 0
	for i := 0; i < 3; i++ {
		if lines, ok := moveSlot(g, 0, 100, 450-int32(i*20)); ok {
			total += lines
		}
		if lines, ok := moveSlot(g, 1, 140, 450-int32(i*20)); ok {
			total += lines
		}
	}
	if total != 3 {
		t.Fatalf("два пальца вверх: %d строк, ждали 3", total)
	}

	// Третий палец: жест не распознаётся.
	liftSlot(g, 0)
	liftSlot(g, 1)
	feedSlot(g, 0, 4, 100, 500)
	feedSlot(g, 1, 5, 140, 500)
	feedSlot(g, 2, 6, 180, 500)
	if lines, ok := moveSlot(g, 0, 100, 450); ok || lines != 0 {
		t.Fatalf("три пальца дали прокрутку: %d", lines)
	}
}

// TestGesture_DirectionAndRemainder - направление и накопление остатка:
// мелкие движения не теряются (двигаем ОБА пальца, как в реальном жесте).
func TestGesture_DirectionAndRemainder(t *testing.T) {
	g := New(20)
	feedSlot(g, 0, 1, 100, 500)
	feedSlot(g, 1, 2, 140, 500)

	moveBoth := func(dy int32) (int, bool) {
		moveSlot(g, 0, 100, 500+dy)
		return moveSlot(g, 1, 140, 500+dy)
	}
	// Вниз (y растёт) => отрицательные строки (к живым строкам).
	if lines, ok := moveBoth(20); !ok || lines != -1 {
		t.Fatalf("палец вниз: lines=%d ok=%v, ждали -1", lines, ok)
	}
	// Остаток: 25 px дали 1 строку и 5 px в запасе, затем ещё 15 px.
	if lines, ok := moveBoth(45); !ok || lines != -1 {
		t.Fatalf("остаток 25px: lines=%d ok=%v, ждали -1", lines, ok)
	}
	if lines, ok := moveBoth(60); !ok || lines != -1 {
		t.Fatalf("добор 15px: lines=%d ok=%v, ждали -1", lines, ok)
	}
}

// TestGesture_Threshold - движение меньше мёртвой зоны не скроллит.
func TestGesture_Threshold(t *testing.T) {
	g := New(20)
	feedSlot(g, 0, 1, 100, 500)
	feedSlot(g, 1, 2, 140, 500)
	moveSlot(g, 0, 100, 495)
	if lines, ok := moveSlot(g, 1, 140, 495); ok || lines != 0 {
		t.Fatalf("движение 5px прокрутило: %d", lines)
	}
}

// TestParseEvent - разбор struct input_event (размер зависит от платформы).
func TestParseEvent(t *testing.T) {
	b := make([]byte, eventSize)
	off := eventSize - 8
	b[off] = 3
	b[off+2] = 0x35
	b[off+4] = 321 & 0xff
	b[off+5] = 321 >> 8
	ev := parseEvent(b)
	if ev.Type != evAbs || ev.Code != absMTX || ev.Value != 321 {
		t.Fatalf("parseEvent = %+v", ev)
	}
}

// TestSupportsMT - определение мультитача по capabilities/abs.
func TestSupportsMT(t *testing.T) {
	dir := t.TempDir()
	mt := filepath.Join(dir, "mt")
	if err := os.WriteFile(mt, []byte("2630000 1000003\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !supportsMT(mt) {
		t.Fatal("MT-устройство не распознано")
	}
	plain := filepath.Join(dir, "plain")
	if err := os.WriteFile(plain, []byte("2e0800000000003\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if supportsMT(plain) {
		t.Fatal("устройство без MT распознано как мультитач")
	}
	if supportsMT(filepath.Join(dir, "missing")) {
		t.Fatal("несуществующий файл распознан")
	}
}

// EOF: "gesture_test.go"
